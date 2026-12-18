package controller

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
)

//go:embed board_profiles.json
var embeddedBoardProfiles []byte

type BoardProfileTemplate struct {
	ID            string          `json:"id"`
	Aliases       []string        `json:"aliases,omitempty"`
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	IsCustom      bool            `json:"is_custom,omitempty"`
	HasRS485      bool            `json:"has_rs485,omitempty"`
	HasCAN        bool            `json:"has_can,omitempty"`
	DefaultConfig json.RawMessage `json:"default_config"`
}

func (s *Service) SetBoardProfilesDir(dir string) {
	s.boardProfilesDir = dir
}

// ListBoardProfiles returns board templates, preferring an external board_profiles.json
// synced to the node data directory so templates can be updated without rebuilding node.
func (s *Service) ListBoardProfiles() ([]BoardProfileTemplate, error) {
	if s.boardProfilesDir != "" {
		diskPath := filepath.Join(s.boardProfilesDir, "board_profiles.json")
		if raw, err := os.ReadFile(diskPath); err == nil {
			var fromDisk []BoardProfileTemplate
			if err := json.Unmarshal(raw, &fromDisk); err == nil && len(fromDisk) > 0 {
				return fromDisk, nil
			}
		}
	}

	var defaults []BoardProfileTemplate
	if err := json.Unmarshal(embeddedBoardProfiles, &defaults); err != nil {
		return nil, err
	}
	return defaults, nil
}
