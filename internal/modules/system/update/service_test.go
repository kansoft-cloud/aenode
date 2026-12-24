package update

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/updater"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestServiceCheckAndAlreadyUpToDate(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/org/repo/releases/latest/download/checksums.txt":
				return &http.Response{
					StatusCode: http.StatusFound,
					Header:     http.Header{"Location": []string{"https://example.test/org/repo/releases/download/v0.0.1/checksums.txt"}},
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    r,
				}, nil
			case "/org/repo/releases/download/v0.0.1/checksums.txt":
				body := strings.Repeat("a", 64) + "  aenode-v0.0.1-linux-amd64\n" +
					strings.Repeat("a", 64) + "  aenode-v0.0.1-darwin-arm64\n" +
					strings.Repeat("a", 64) + "  aenode-v0.0.1-darwin-amd64\n" +
					strings.Repeat("a", 64) + "  aenode-v0.0.1-linux-arm64\n" +
					strings.Repeat("a", 64) + "  aenode-v0.0.1-windows-amd64.exe\n"
				return &http.Response{
					StatusCode:    http.StatusOK,
					ContentLength: int64(len(body)),
					Body:          io.NopCloser(strings.NewReader(body)),
					Request:       r,
				}, nil
			default:
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
			}
		}),
	}

	svc := NewService(&updater.Client{
		HTTPClient: httpClient,
		Repo:       "org/repo",
		BaseURL:    "https://example.test",
	}, nil, nil, nil)

	res, err := svc.Check(context.Background())
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if res.LatestVersion != "v0.0.1" {
		t.Fatalf("LatestVersion = %q, want v0.0.1", res.LatestVersion)
	}

	status := svc.GetStatus()
	if status.LastCheck == nil || status.LastCheck.LatestVersion != "v0.0.1" {
		t.Fatalf("expected LastCheck to be cached, got %+v", status.LastCheck)
	}
	if status.Progress.Stage != "idle" {
		t.Fatalf("expected idle progress, got %q", status.Progress.Stage)
	}

	if !res.HasUpdate && !res.SameVersionDiffHash {
		_, err = svc.Apply(context.Background(), false)
		if !errors.Is(err, ErrAlreadyUpToDate) {
			t.Fatalf("expected ErrAlreadyUpToDate, got %v", err)
		}
	}
}
