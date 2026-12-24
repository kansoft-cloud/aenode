package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		name     string
		cur      string
		target   string
		curSHA   string
		expSHA   string
		wantUpd  bool
		wantDiff bool
	}{
		{"beta to stable", "v1.2.1-beta", "v1.2.1", "aaa", "bbb", true, false},
		{"older to newer", "v1.2.1", "v1.2.2", "aaa", "bbb", true, false},
		{"same version same hash", "v1.2.1", "v1.2.1", "aaa", "aaa", false, false},
		{"same version diff hash", "v1.2.1", "v1.2.1", "aaa", "bbb", false, true},
		{"newer than latest", "v1.3.0", "v1.2.2", "aaa", "bbb", false, false},
		{"dev build", "dev", "v1.2.2", "aaa", "bbb", true, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upd, diff := CompareVersions(tc.cur, tc.target, tc.curSHA, tc.expSHA)
			if upd != tc.wantUpd || diff != tc.wantDiff {
				t.Fatalf("got (%v, %v), want (%v, %v)", upd, diff, tc.wantUpd, tc.wantDiff)
			}
		})
	}
}

func TestCheckDownloadStageAndApply(t *testing.T) {
	binPayload := []byte("new-aenode-binary-payload")
	envPayload := []byte("PORT=8080\n")
	binSum := sha256Hex(binPayload)
	envSum := sha256Hex(envPayload)

	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	assetName := fmt.Sprintf("aenode-v9.9.9-%s-%s%s", runtime.GOOS, runtime.GOARCH, ext)
	checksumsBody := fmt.Sprintf("%s  %s\n%s  env.example\n", binSum, assetName, envSum)

	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/org/repo/releases/latest/download/checksums.txt":
				return &http.Response{
					StatusCode: http.StatusFound,
					Header:     http.Header{"Location": []string{"https://example.test/org/repo/releases/download/v9.9.9/checksums.txt"}},
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    r,
				}, nil
			case "/org/repo/releases/download/v9.9.9/checksums.txt":
				return &http.Response{
					StatusCode: http.StatusFound,
					Header:     http.Header{"Location": []string{"https://objects.githubusercontent.com/asset/checksums.txt"}},
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    r,
				}, nil
			case "/asset/checksums.txt":
				return &http.Response{
					StatusCode:    http.StatusOK,
					ContentLength: int64(len(checksumsBody)),
					Body:          io.NopCloser(strings.NewReader(checksumsBody)),
					Request:       r,
				}, nil
			case "/org/repo/releases/download/v9.9.9/" + assetName:
				return &http.Response{
					StatusCode:    http.StatusOK,
					ContentLength: int64(len(binPayload)),
					Body:          io.NopCloser(bytes.NewReader(binPayload)),
					Request:       r,
				}, nil
			case "/org/repo/releases/download/v9.9.9/env.example":
				return &http.Response{
					StatusCode:    http.StatusOK,
					ContentLength: int64(len(envPayload)),
					Body:          io.NopCloser(bytes.NewReader(envPayload)),
					Request:       r,
				}, nil
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader("not found")),
					Request:    r,
				}, nil
			}
		}),
	}

	client := &Client{
		HTTPClient: httpClient,
		Repo:       "org/repo",
		BaseURL:    "https://example.test",
	}

	res, err := client.Check(context.Background(), "")
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if res.LatestVersion != "v9.9.9" {
		t.Fatalf("LatestVersion = %q, want v9.9.9", res.LatestVersion)
	}
	if res.AssetName != assetName || res.ExpectedSHA256 != binSum {
		t.Fatalf("unexpected asset/checksum: %+v", res)
	}

	tmpDir := t.TempDir()
	exePath := filepath.Join(tmpDir, "aenode"+ext)
	if err := os.WriteFile(exePath, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	var stages []string
	stagedBin, stagedEnv, err := client.DownloadAndStage(context.Background(), res, tmpDir, func(p Progress) {
		if len(stages) == 0 || stages[len(stages)-1] != p.Stage {
			stages = append(stages, p.Stage)
		}
	})
	if err != nil {
		t.Fatalf("DownloadAndStage failed: %v", err)
	}
	if len(stages) == 0 || stages[0] != "downloading" || stages[len(stages)-1] != "verifying" {
		t.Fatalf("unexpected progress stages: %v", stages)
	}

	backupPath, err := ApplyBinary(exePath, stagedBin, stagedEnv)
	if err != nil {
		t.Fatalf("ApplyBinary failed: %v", err)
	}

	gotBin, err := os.ReadFile(exePath)
	if err != nil || string(gotBin) != string(binPayload) {
		t.Fatalf("applied binary mismatch: got %q, err %v", string(gotBin), err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, ".env")); err != nil {
		t.Fatalf("expected .env to be created: %v", err)
	}

	if err := RollbackBinary(exePath, backupPath); err != nil {
		t.Fatalf("RollbackBinary failed: %v", err)
	}
	rolledBack, err := os.ReadFile(exePath)
	if err != nil || string(rolledBack) != "old-binary" {
		t.Fatalf("rollback mismatch: got %q, err %v", string(rolledBack), err)
	}
}

func TestDownloadAndStageChecksumMismatch(t *testing.T) {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	assetName := fmt.Sprintf("aenode-v1.0.0-%s-%s%s", runtime.GOOS, runtime.GOARCH, ext)

	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				ContentLength: 15,
				Body:          io.NopCloser(strings.NewReader("corrupted-bytes")),
				Request:       r,
			}, nil
		}),
	}

	client := &Client{
		HTTPClient: httpClient,
		Repo:       "org/repo",
		BaseURL:    "https://example.test",
	}

	check := &CheckResult{
		LatestVersion:  "v1.0.0",
		AssetName:      assetName,
		ExpectedSHA256: strings.Repeat("0", 64),
		Checksums:      map[string]string{assetName: strings.Repeat("0", 64)},
	}

	_, _, err := client.DownloadAndStage(context.Background(), check, t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
