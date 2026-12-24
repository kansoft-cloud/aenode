package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/version"
	"golang.org/x/mod/semver"
)

const (
	DefaultRepo    = "kansoft-cloud/aenode"
	DefaultBaseURL = "https://github.com"
)

type CheckResult struct {
	CurrentVersion      string            `json:"current_version"`
	LatestVersion       string            `json:"latest_version"`
	HasUpdate           bool              `json:"has_update"`
	SameVersionDiffHash bool              `json:"same_version_diff_hash"`
	AssetName           string            `json:"asset_name"`
	ExpectedSHA256      string            `json:"expected_sha256"`
	CurrentSHA256       string            `json:"current_sha256"`
	ReleaseURL          string            `json:"release_url"`
	CheckedAt           time.Time         `json:"checked_at"`
	Checksums           map[string]string `json:"-"`
}

type Progress struct {
	Stage           string `json:"stage"`
	DownloadedBytes int64  `json:"downloaded_bytes"`
	TotalBytes      int64  `json:"total_bytes"`
	Percent         int    `json:"percent"`
	TargetVersion   string `json:"target_version,omitempty"`
	Error           string `json:"error,omitempty"`
}

type Client struct {
	HTTPClient *http.Client
	Repo       string
	BaseURL    string
}

func DefaultRepoName() string {
	if r := strings.TrimSpace(os.Getenv("AE_REPO")); r != "" {
		return r
	}
	return DefaultRepo
}

func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{Timeout: 5 * time.Minute},
		Repo:       DefaultRepoName(),
		BaseURL:    DefaultBaseURL,
	}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c *Client) repo() string {
	if strings.TrimSpace(c.Repo) != "" {
		return strings.TrimSpace(c.Repo)
	}
	return DefaultRepoName()
}

func (c *Client) baseURL() string {
	if strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	}
	return DefaultBaseURL
}

func (c *Client) releaseFileURL(tag, file string) string {
	if tag == "" || tag == "latest" {
		return fmt.Sprintf("%s/%s/releases/latest/download/%s", c.baseURL(), c.repo(), file)
	}
	return fmt.Sprintf("%s/%s/releases/download/%s/%s", c.baseURL(), c.repo(), tag, file)
}

func (c *Client) releaseTagURL(tag string) string {
	return fmt.Sprintf("%s/%s/releases/tag/%s", c.baseURL(), c.repo(), tag)
}

func (c *Client) Check(ctx context.Context, targetVersion string) (*CheckResult, error) {
	tag := strings.TrimSpace(targetVersion)
	isLatest := tag == "" || tag == "latest"

	var redirectTag string
	baseClient := c.httpClient()
	checkClient := *baseClient
	prevCheckRedirect := baseClient.CheckRedirect
	checkClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if t := extractTagFromURLPath(req.URL.Path); t != "" {
			redirectTag = t
		}
		if prevCheckRedirect != nil {
			return prevCheckRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}

	checksumURL := c.releaseFileURL(tag, "checksums.txt")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := checkClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch checksums.txt: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch checksums.txt: unexpected HTTP %d", resp.StatusCode)
	}

	checksums, err := parseChecksums(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse checksums.txt: %w", err)
	}

	resolvedTag := tag
	if isLatest {
		resolvedTag = redirectTag
		if resolvedTag == "" {
			resolvedTag = extractTagFromURLPath(resp.Request.URL.Path)
		}
		if resolvedTag == "" {
			resolvedTag = extractTagFromChecksums(checksums, runtime.GOOS, runtime.GOARCH)
		}
		if resolvedTag == "" {
			return nil, errors.New("could not resolve latest release tag from redirect URL")
		}
	}

	assetName, expectedSHA, err := resolveAsset(checksums, resolvedTag, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return nil, err
	}

	currentVer := version.Current()
	var currentSHA string
	if exePath, exeErr := ResolveExecutable(); exeErr == nil {
		currentSHA, _ = FileSHA256(exePath)
	}

	hasUpdate, sameVerDiffHash := CompareVersions(currentVer, resolvedTag, currentSHA, expectedSHA)

	return &CheckResult{
		CurrentVersion:      currentVer,
		LatestVersion:       resolvedTag,
		HasUpdate:           hasUpdate,
		SameVersionDiffHash: sameVerDiffHash,
		AssetName:           assetName,
		ExpectedSHA256:      expectedSHA,
		CurrentSHA256:       currentSHA,
		ReleaseURL:          c.releaseTagURL(resolvedTag),
		CheckedAt:           time.Now().UTC(),
		Checksums:           checksums,
	}, nil
}

func extractTagFromURLPath(urlPath string) string {
	const marker = "/releases/download/"
	idx := strings.Index(urlPath, marker)
	if idx < 0 {
		return ""
	}
	rest := urlPath[idx+len(marker):]
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) < 1 {
		return ""
	}
	return strings.TrimSpace(parts[0])
}

func extractTagFromChecksums(checksums map[string]string, goos, goarch string) string {
	ext := ""
	if goos == "windows" {
		ext = ".exe"
	}
	suffix := fmt.Sprintf("-%s-%s%s", goos, goarch, ext)
	for name := range checksums {
		if strings.HasPrefix(name, "aenode-") && strings.HasSuffix(name, suffix) {
			tag := strings.TrimSuffix(strings.TrimPrefix(name, "aenode-"), suffix)
			if tag != "" {
				return tag
			}
		}
	}
	return ""
}

func parseChecksums(r io.Reader) (map[string]string, error) {
	out := make(map[string]string)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		if len(hash) == 64 {
			out[name] = hash
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("checksums.txt is empty or invalid")
	}
	return out, nil
}

func resolveAsset(checksums map[string]string, tag, goos, goarch string) (string, string, error) {
	ext := ""
	if goos == "windows" {
		ext = ".exe"
	}
	preferred := fmt.Sprintf("aenode-%s-%s-%s%s", tag, goos, goarch, ext)
	if hash, ok := checksums[preferred]; ok {
		return preferred, hash, nil
	}
	suffix := fmt.Sprintf("-%s-%s%s", goos, goarch, ext)
	for name, hash := range checksums {
		if strings.HasPrefix(name, "aenode-") && strings.HasSuffix(name, suffix) {
			return name, hash, nil
		}
	}
	return "", "", fmt.Errorf("no release asset found for %s/%s", goos, goarch)
}

func CompareVersions(currentVer, targetVer, currentSHA, expectedSHA string) (hasUpdate bool, sameVersionDiffHash bool) {
	if semver.IsValid(currentVer) && semver.IsValid(targetVer) {
		cmp := semver.Compare(currentVer, targetVer)
		if cmp < 0 {
			return true, false
		}
		if cmp == 0 && currentSHA != "" && expectedSHA != "" && !strings.EqualFold(currentSHA, expectedSHA) {
			return false, true
		}
		return false, false
	}

	if currentVer != targetVer {
		return true, false
	}
	if currentSHA != "" && expectedSHA != "" && !strings.EqualFold(currentSHA, expectedSHA) {
		return false, true
	}
	return false, false
}

func ResolveExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (c *Client) DownloadAndStage(ctx context.Context, check *CheckResult, exeDir string, onProgress func(Progress)) (stagedBinPath, stagedEnvPath string, err error) {
	if check == nil {
		return "", "", errors.New("missing check result")
	}

	cleanup := func() {
		if stagedBinPath != "" {
			_ = os.Remove(stagedBinPath)
		}
		if stagedEnvPath != "" {
			_ = os.Remove(stagedEnvPath)
		}
	}

	binTmp, err := os.CreateTemp(exeDir, ".aenode.new.*")
	if err != nil {
		return "", "", fmt.Errorf("create temp file in %s (check write permissions): %w", exeDir, err)
	}
	stagedBinPath = binTmp.Name()
	_ = binTmp.Close()

	emit := func(p Progress) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	binURL := c.releaseFileURL(check.LatestVersion, check.AssetName)
	actualSHA, err := c.downloadFileWithProgress(ctx, binURL, stagedBinPath, check.LatestVersion, emit)
	if err != nil {
		cleanup()
		return "", "", fmt.Errorf("download %s: %w", check.AssetName, err)
	}

	emit(Progress{
		Stage:           "verifying",
		DownloadedBytes: 0,
		TotalBytes:      0,
		Percent:         100,
		TargetVersion:   check.LatestVersion,
	})

	if !strings.EqualFold(actualSHA, check.ExpectedSHA256) {
		cleanup()
		return "", "", fmt.Errorf("checksum mismatch for %s: expected %s, got %s", check.AssetName, check.ExpectedSHA256, actualSHA)
	}

	if runtime.GOOS != "windows" {
		if err := os.Chmod(stagedBinPath, 0o755); err != nil {
			cleanup()
			return "", "", fmt.Errorf("chmod staged binary: %w", err)
		}
	}

	if expectedEnvSHA, ok := check.Checksums["env.example"]; ok && expectedEnvSHA != "" {
		envTmp, err := os.CreateTemp(exeDir, ".aenode.env.*")
		if err != nil {
			cleanup()
			return "", "", fmt.Errorf("create temp env.example: %w", err)
		}
		stagedEnvPath = envTmp.Name()
		_ = envTmp.Close()

		envURL := c.releaseFileURL(check.LatestVersion, "env.example")
		actualEnvSHA, err := c.downloadFileWithProgress(ctx, envURL, stagedEnvPath, check.LatestVersion, nil)
		if err != nil {
			cleanup()
			return "", "", fmt.Errorf("download env.example: %w", err)
		}
		if !strings.EqualFold(actualEnvSHA, expectedEnvSHA) {
			cleanup()
			return "", "", fmt.Errorf("checksum mismatch for env.example: expected %s, got %s", expectedEnvSHA, actualEnvSHA)
		}
	}

	return stagedBinPath, stagedEnvPath, nil
}

func (c *Client) downloadFileWithProgress(ctx context.Context, url, destPath, targetVersion string, onProgress func(Progress)) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected HTTP %d", resp.StatusCode)
	}

	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()

	total := resp.ContentLength
	h := sha256.New()
	mw := io.MultiWriter(f, h)

	if onProgress != nil {
		onProgress(Progress{
			Stage:         "downloading",
			TotalBytes:    total,
			TargetVersion: targetVersion,
		})
	}

	buf := make([]byte, 32*1024)
	var downloaded int64
	lastPercent := -1
	lastEmit := time.Now()

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := mw.Write(buf[:n]); writeErr != nil {
				return "", writeErr
			}
			downloaded += int64(n)

			if onProgress != nil {
				percent := 0
				if total > 0 {
					percent = int(downloaded * 100 / total)
					if percent > 100 {
						percent = 100
					}
				}
				now := time.Now()
				if percent != lastPercent || now.Sub(lastEmit) >= 150*time.Millisecond {
					onProgress(Progress{
						Stage:           "downloading",
						DownloadedBytes: downloaded,
						TotalBytes:      total,
						Percent:         percent,
						TargetVersion:   targetVersion,
					})
					lastPercent = percent
					lastEmit = now
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}

	if onProgress != nil {
		percent := 100
		if total > 0 {
			percent = int(downloaded * 100 / total)
			if percent > 100 {
				percent = 100
			}
		}
		onProgress(Progress{
			Stage:           "downloading",
			DownloadedBytes: downloaded,
			TotalBytes:      total,
			Percent:         percent,
			TargetVersion:   targetVersion,
		})
	}

	if err := f.Close(); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

func syncEnvFiles(exeDir, stagedEnvPath string) error {
	if stagedEnvPath == "" {
		return nil
	}
	envExampleDest := filepath.Join(exeDir, "env.example")
	if err := os.Rename(stagedEnvPath, envExampleDest); err != nil {
		return fmt.Errorf("update env.example: %w", err)
	}
	envDest := filepath.Join(exeDir, ".env")
	if _, err := os.Stat(envDest); os.IsNotExist(err) {
		data, readErr := os.ReadFile(envExampleDest)
		if readErr == nil {
			_ = os.WriteFile(envDest, data, 0o644)
		}
	}
	return nil
}

func CleanupOldBinary(exePath string) {
	if exePath == "" {
		return
	}
	_ = os.Remove(exePath + ".old")
	_ = os.Remove(exePath + ".bak")
}
