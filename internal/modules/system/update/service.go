package update

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/daemon"
	"github.com/kansoft-cloud/aenode/internal/platform/eventbus"
	"github.com/kansoft-cloud/aenode/internal/updater"
	"github.com/kansoft-cloud/aenode/internal/version"
)

var (
	ErrUpdateInProgress = errors.New("update already in progress")
	ErrAlreadyUpToDate  = errors.New("already up to date")
)

type Service struct {
	client    *updater.Client
	bus       *eventbus.Bus
	logger    *slog.Logger
	restartFn func()

	mu        sync.Mutex
	updating  bool
	lastCheck *updater.CheckResult
	progress  updater.Progress
}

func NewService(client *updater.Client, bus *eventbus.Bus, logger *slog.Logger, restartFn func()) *Service {
	if client == nil {
		client = updater.NewClient()
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		client:    client,
		bus:       bus,
		logger:    logger.With("component", "system_update"),
		restartFn: restartFn,
		progress:  updater.Progress{Stage: "idle"},
	}
}

func (s *Service) NodeInfo() NodeInfo {
	return NodeInfo{
		Version:   version.Current(),
		Commit:    version.CommitHash(),
		BuildDate: version.BuiltAt(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		RunMode:   daemon.RunMode(),
	}
}

func (s *Service) GetStatus() StatusResponse {
	s.mu.Lock()
	defer s.mu.Unlock()

	var lastCheckCopy *updater.CheckResult
	if s.lastCheck != nil {
		c := *s.lastCheck
		lastCheckCopy = &c
	}

	return StatusResponse{
		Node:      s.NodeInfo(),
		LastCheck: lastCheckCopy,
		Progress:  s.progress,
	}
}

func (s *Service) Check(ctx context.Context) (*updater.CheckResult, error) {
	res, err := s.client.Check(ctx, "")
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.lastCheck = res
	s.mu.Unlock()

	c := *res
	return &c, nil
}

func (s *Service) Apply(ctx context.Context, force bool) (updater.Progress, error) {
	s.mu.Lock()
	if s.updating {
		s.mu.Unlock()
		return updater.Progress{}, ErrUpdateInProgress
	}
	lastCheck := s.lastCheck
	s.updating = true
	s.progress = updater.Progress{Stage: "checking"}
	s.mu.Unlock()

	s.publishProgress(updater.Progress{Stage: "checking"})

	if lastCheck == nil {
		res, err := s.client.Check(ctx, "")
		if err != nil {
			s.failUpdate(err, "")
			return updater.Progress{}, err
		}
		lastCheck = res
		s.mu.Lock()
		s.lastCheck = res
		s.mu.Unlock()
	}

	if !lastCheck.HasUpdate && !lastCheck.SameVersionDiffHash && !force {
		s.mu.Lock()
		s.updating = false
		s.progress = updater.Progress{Stage: "idle"}
		s.mu.Unlock()
		return updater.Progress{}, ErrAlreadyUpToDate
	}

	exePath, err := updater.ResolveExecutable()
	if err != nil {
		s.failUpdate(err, lastCheck.LatestVersion)
		return updater.Progress{}, err
	}

	initial := updater.Progress{
		Stage:         "downloading",
		TargetVersion: lastCheck.LatestVersion,
	}
	s.setProgress(initial)

	go s.runApply(lastCheck, exePath)

	return initial, nil
}

func (s *Service) runApply(check *updater.CheckResult, exePath string) {
	exeDir := filepath.Dir(exePath)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	stagedBin, stagedEnv, err := s.client.DownloadAndStage(ctx, check, exeDir, func(p updater.Progress) {
		s.setProgress(p)
	})
	if err != nil {
		s.logger.Error("download update failed", "error", err)
		s.failUpdate(err, check.LatestVersion)
		return
	}

	s.setProgress(updater.Progress{
		Stage:         "applying",
		Percent:       100,
		TargetVersion: check.LatestVersion,
	})

	if _, err := updater.ApplyBinary(exePath, stagedBin, stagedEnv); err != nil {
		_ = os.Remove(stagedBin)
		if stagedEnv != "" {
			_ = os.Remove(stagedEnv)
		}
		s.logger.Error("apply update binary failed", "error", err)
		s.failUpdate(err, check.LatestVersion)
		return
	}

	s.setProgress(updater.Progress{
		Stage:         "restarting",
		Percent:       100,
		TargetVersion: check.LatestVersion,
	})

	// Allow WebSocket broadcast to flush before shutting down the HTTP server.
	time.Sleep(400 * time.Millisecond)
	if s.restartFn != nil {
		s.restartFn()
	}
}

func (s *Service) setProgress(p updater.Progress) {
	s.mu.Lock()
	s.progress = p
	s.mu.Unlock()
	s.publishProgress(p)
}

func (s *Service) failUpdate(err error, targetVersion string) {
	p := updater.Progress{
		Stage:         "failed",
		TargetVersion: targetVersion,
		Error:         err.Error(),
	}
	s.mu.Lock()
	s.updating = false
	s.progress = p
	s.mu.Unlock()
	s.publishProgress(p)
}

func (s *Service) publishProgress(p updater.Progress) {
	if s.bus != nil {
		s.bus.Publish("system.update", p)
	}
}
