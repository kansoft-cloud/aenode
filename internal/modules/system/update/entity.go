package update

import "github.com/kansoft-cloud/aenode/internal/updater"

type NodeInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit,omitempty"`
	BuildDate string `json:"build_date,omitempty"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	RunMode   string `json:"run_mode"`
}

type StatusResponse struct {
	Node      NodeInfo             `json:"node"`
	LastCheck *updater.CheckResult `json:"last_check"`
	Progress  updater.Progress     `json:"progress"`
}

type ApplyRequest struct {
	Force bool `json:"force"`
}
