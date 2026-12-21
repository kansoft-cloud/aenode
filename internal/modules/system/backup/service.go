package backup

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var ErrRestoreInProgress = errors.New("backup restore already in progress")

func PendingRestorePath(dbPath string) string {
	return dbPath + ".restore"
}

type Service struct {
	db        *sql.DB
	dbPath    string
	nodeCode  string
	tempDir   string
	restartFn func()
	mu        sync.Mutex
	restoring bool
}

func NewService(db *sql.DB, nodeCode, tempDir string) *Service {
	if tempDir == "" {
		tempDir = os.TempDir()
	}
	if nodeCode == "" {
		nodeCode = "node"
	}
	return &Service{
		db:       db,
		nodeCode: nodeCode,
		tempDir:  tempDir,
	}
}

func (s *Service) SetDBPath(dbPath string) {
	s.dbPath = dbPath
}

func (s *Service) DBPath() string {
	return s.dbPath
}

func (s *Service) SetRestartFn(fn func()) {
	s.restartFn = fn
}

// CreateSnapshotArchive creates a SQLite online snapshot via VACUUM INTO,
// compresses it with gzip into a temporary .db.gz archive, computes SHA-256 and returns metadata.
// Caller is responsible for calling the returned cleanup function when done.
func (s *Service) CreateSnapshotArchive(ctx context.Context) (*ExportResult, *os.File, func(), error) {
	tempDB := filepath.Join(s.tempDir, fmt.Sprintf("ae_snap_%d.db", time.Now().UnixNano()))
	defer os.Remove(tempDB)

	// 1. Transactionally consistent online snapshot via VACUUM INTO
	query := fmt.Sprintf("VACUUM INTO '%s'", tempDB)
	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return nil, nil, nil, fmt.Errorf("sqlite vacuum into failed: %w", err)
	}

	snapFile, err := os.Open(tempDB)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open raw snapshot file: %w", err)
	}
	defer snapFile.Close()

	rawStat, err := snapFile.Stat()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("stat raw snapshot: %w", err)
	}

	// 2. Compress into temporary .gz file and compute SHA-256
	tempGZ := filepath.Join(s.tempDir, fmt.Sprintf("ae_snap_%d.db.gz", time.Now().UnixNano()))
	gzFile, err := os.OpenFile(tempGZ, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create temp gzip file: %w", err)
	}

	hasher := sha256.New()
	mw := io.MultiWriter(gzFile, hasher)
	gzWriter := gzip.NewWriter(mw)

	buf := make([]byte, 32*1024)
	for {
		if ctx.Err() != nil {
			_ = gzFile.Close()
			_ = os.Remove(tempGZ)
			return nil, nil, nil, ctx.Err()
		}
		n, rErr := snapFile.Read(buf)
		if n > 0 {
			if _, wErr := gzWriter.Write(buf[:n]); wErr != nil {
				_ = gzFile.Close()
				_ = os.Remove(tempGZ)
				return nil, nil, nil, fmt.Errorf("gzip write error: %w", wErr)
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = gzFile.Close()
			_ = os.Remove(tempGZ)
			return nil, nil, nil, fmt.Errorf("read snapshot error: %w", rErr)
		}
	}

	if err := gzWriter.Close(); err != nil {
		_ = gzFile.Close()
		_ = os.Remove(tempGZ)
		return nil, nil, nil, fmt.Errorf("close gzip writer: %w", err)
	}

	// Rewind the gz file for reader
	if _, err := gzFile.Seek(0, io.SeekStart); err != nil {
		_ = gzFile.Close()
		_ = os.Remove(tempGZ)
		return nil, nil, nil, fmt.Errorf("seek gz file: %w", err)
	}

	gzStat, err := gzFile.Stat()
	if err != nil {
		_ = gzFile.Close()
		_ = os.Remove(tempGZ)
		return nil, nil, nil, fmt.Errorf("stat gz file: %w", err)
	}

	hashStr := hex.EncodeToString(hasher.Sum(nil))
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	fileName := fmt.Sprintf("backup-%s.db.gz", timestamp)

	cleanup := func() {
		_ = gzFile.Close()
		_ = os.Remove(tempGZ)
	}

	return &ExportResult{
		FileName:            fileName,
		SizeBytes:           rawStat.Size(),
		CompressedSizeBytes: gzStat.Size(),
		SHA256:              hashStr,
		CreatedAt:           time.Now().UTC(),
	}, gzFile, cleanup, nil
}

// RestoreFromArchive decompresses a .db.gz archive, verifies integrity with SQLite PRAGMA,
// stages the candidate database (.db.restore), and triggers self-restart so the swap runs after db.Close().
func (s *Service) RestoreFromArchive(ctx context.Context, r io.Reader) error {
	if err := s.StageRestoreFromArchive(ctx, r); err != nil {
		return err
	}
	s.ScheduleRestart()
	return nil
}

// StageRestoreFromArchive decompresses a .db.gz archive, verifies integrity with SQLite PRAGMA,
// and stages the candidate database (.db.restore) without triggering restart yet.
func (s *Service) StageRestoreFromArchive(ctx context.Context, r io.Reader) error {
	if s.dbPath == "" {
		return errors.New("dbPath not configured for restore")
	}

	s.mu.Lock()
	if s.restoring {
		s.mu.Unlock()
		return ErrRestoreInProgress
	}
	s.restoring = true
	s.mu.Unlock()

	scheduled := false
	defer func() {
		if !scheduled {
			s.mu.Lock()
			s.restoring = false
			s.mu.Unlock()
		}
	}()

	gzReader, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("invalid gzip archive: %w", err)
	}
	defer gzReader.Close()

	tempRestoreDB := filepath.Join(filepath.Dir(s.dbPath), fmt.Sprintf("ae_restore_%d.db", time.Now().UnixNano()))
	defer os.Remove(tempRestoreDB)

	tempFile, err := os.OpenFile(tempRestoreDB, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create temp restore db: %w", err)
	}

	if _, err := io.Copy(tempFile, gzReader); err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("extract restore db: %w", err)
	}
	_ = tempFile.Close()

	// 1. Kiểm tra tính toàn vẹn CSDL bằng PRAGMA integrity_check
	testDB, err := sql.Open("sqlite", tempRestoreDB)
	if err != nil {
		return fmt.Errorf("open restore candidate db: %w", err)
	}
	var checkResult string
	err = testDB.QueryRowContext(ctx, "PRAGMA integrity_check;").Scan(&checkResult)
	_ = testDB.Close()
	if err != nil || checkResult != "ok" {
		return fmt.Errorf("integrity check failed: %s (err: %v)", checkResult, err)
	}

	// 2. Stage file CSDL mới để hoán đổi an toàn sau khi đóng DB và shutdown
	if err := os.Rename(tempRestoreDB, PendingRestorePath(s.dbPath)); err != nil {
		return fmt.Errorf("stage restored db: %w", err)
	}
	scheduled = true
	return nil
}

// ScheduleRestart triggers the configured restart callback or exits after 1s.
func (s *Service) ScheduleRestart() {
	if s.restartFn != nil {
		s.restartFn()
		return
	}
	go func() {
		time.Sleep(time.Second)
		os.Exit(0)
	}()
}

// ApplyPendingRestore swaps a staged .db.restore file into dbPath before the database is opened.
func ApplyPendingRestore(dbPath string) (bool, error) {
	if dbPath == "" {
		return false, nil
	}
	pendingPath := PendingRestorePath(dbPath)
	if _, err := os.Stat(pendingPath); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("stat pending restore db: %w", err)
	}

	bakPath := dbPath + ".bak"
	_ = os.Remove(bakPath)
	hadExisting := false
	if _, err := os.Stat(dbPath); err == nil {
		if err := os.Rename(dbPath, bakPath); err != nil {
			return false, fmt.Errorf("backup existing db to .bak: %w", err)
		}
		hadExisting = true
	}

	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	if err := os.Rename(pendingPath, dbPath); err != nil {
		if hadExisting {
			_ = os.Rename(bakPath, dbPath)
		}
		_ = os.Remove(pendingPath)
		return false, fmt.Errorf("atomic rename restored db: %w", err)
	}

	return true, nil
}

