package metrics

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCollector_CollectDatabase_SmallWithWAL(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "node.db")
	walPath := dbPath + "-wal"

	dbData := bytes.Repeat([]byte("aenode-sqlite-page-data-"), 2000) // ~48 KB
	walData := bytes.Repeat([]byte("wal-frame-"), 1000)             // ~10 KB

	if err := os.WriteFile(dbPath, dbData, 0o600); err != nil {
		t.Fatalf("write db: %v", err)
	}
	if err := os.WriteFile(walPath, walData, 0o600); err != nil {
		t.Fatalf("write wal: %v", err)
	}

	c := NewCollector(dir, dbPath)
	got := c.CollectDatabase()
	wantSize := uint64(len(dbData) + len(walData))

	if got.SizeBytes != wantSize {
		t.Fatalf("SizeBytes = %d, want %d", got.SizeBytes, wantSize)
	}
	if got.EstimatedGzipBytes == 0 || got.EstimatedGzipBytes > wantSize {
		t.Fatalf("EstimatedGzipBytes = %d, want in (0, %d]", got.EstimatedGzipBytes, wantSize)
	}

	// Second call with unchanged files hits cache and returns identical result.
	got2 := c.CollectDatabase()
	if got2 != got {
		t.Fatalf("cached CollectDatabase() = %+v, want %+v", got2, got)
	}
}

func TestCollector_CollectDatabase_LargeSampled(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "node.db")

	dbData := bytes.Repeat([]byte("compressible-row-payload-"), 45000) // > 1 MB (> 512 KB)
	if err := os.WriteFile(dbPath, dbData, 0o600); err != nil {
		t.Fatalf("write large db: %v", err)
	}

	c := NewCollector(dir, dbPath)
	got := c.CollectDatabase()
	wantSize := uint64(len(dbData))

	if got.SizeBytes != wantSize {
		t.Fatalf("SizeBytes = %d, want %d", got.SizeBytes, wantSize)
	}
	if got.EstimatedGzipBytes == 0 || got.EstimatedGzipBytes >= wantSize {
		t.Fatalf("EstimatedGzipBytes = %d, want in (0, %d)", got.EstimatedGzipBytes, wantSize)
	}
}

func TestCollector_CollectDatabase_MissingOrEmpty(t *testing.T) {
	c := NewCollector(t.TempDir(), "")
	if got := c.CollectDatabase(); got != (DatabaseMetrics{}) {
		t.Fatalf("empty dbPath = %+v, want zero", got)
	}

	c2 := NewCollector(t.TempDir(), filepath.Join(t.TempDir(), "missing.db"))
	if got := c2.CollectDatabase(); got != (DatabaseMetrics{}) {
		t.Fatalf("missing dbPath = %+v, want zero", got)
	}
}
