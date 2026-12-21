package controller

import (
	"encoding/json"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/optional"
)

type ControllerType struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	DisplayOrder int     `json:"display_order"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

type ControllerTypeRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ControllerZoneRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ControllerConnection struct {
	ID           string `json:"id"`
	ControllerID string `json:"controller_id"`
	Protocol     string `json:"protocol"`
	DeviceID     string `json:"device_id,omitempty"`
	Endpoint     string `json:"endpoint,omitempty"`
	Credentials  string `json:"credentials,omitempty"`
	Status       string `json:"status"`
	PairedAt     string `json:"paired_at"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type Controller struct {
	ID             string                `json:"id"`
	Code           string                `json:"code"`
	Name           string                `json:"name"`
	Description    *string               `json:"description,omitempty"`
	TypeID         *string               `json:"type_id,omitempty"`
	ZoneID         *string               `json:"zone_id,omitempty"`
	Protocol       string                `json:"protocol"`
	IsEnabled      bool                  `json:"is_enabled"`
	IsOnline       bool                  `json:"is_online"`
	SimulationMode bool                  `json:"simulation_mode"`
	DisplayOrder   int                   `json:"display_order"`
	Metadata       *string               `json:"metadata,omitempty"`
	LastSeenAt     *string               `json:"last_seen_at,omitempty"`
	CreatedAt      string                `json:"created_at"`
	UpdatedAt      string                `json:"updated_at"`
	Type           *ControllerTypeRef    `json:"type,omitempty"`
	Zone           *ControllerZoneRef    `json:"zone,omitempty"`
	Connection     *ControllerConnection `json:"connection,omitempty"`
	Runtime        *ControllerRuntime    `json:"runtime,omitempty"`
}

type ControllerRuntime struct {
	Edge ControllerEdgeRuntime `json:"edge"`
}

type ControllerEdgeRuntime struct {
	IsOnline        bool    `json:"is_online"`
	LastSeenAt      *string `json:"last_seen_at,omitempty"`
	FirmwareVersion *string `json:"firmware_version,omitempty"`
	MACAddress      *string `json:"mac_address,omitempty"`
	IPAddress       *string `json:"ip_address,omitempty"`
	HardwareRev     *string `json:"hardware_rev,omitempty"`
	CPU             *string `json:"cpu,omitempty"`
	RS              *string `json:"rs,omitempty"`
	RT              *string `json:"rt,omitempty"`
	RU              *string `json:"ru,omitempty"`
	TP              *string `json:"tp,omitempty"`
	UP              *string `json:"up,omitempty"`
}

func (c *Controller) BuildRuntime() {
	edge := ControllerEdgeRuntime{
		IsOnline:   c.IsOnline,
		LastSeenAt: c.LastSeenAt,
	}
	if c.Metadata != nil && *c.Metadata != "" {
		var meta struct {
			Firmware    string `json:"firmware"`
			FW          string `json:"fw"`
			IP          string `json:"ip"`
			MAC         string `json:"mac"`
			HardwareRev string `json:"hardware_rev"`
			HW          string `json:"hw"`
		}
		if err := json.Unmarshal([]byte(*c.Metadata), &meta); err == nil {
			fw := meta.Firmware
			if fw == "" {
				fw = meta.FW
			}
			if fw != "" {
				edge.FirmwareVersion = &fw
			}
			if meta.IP != "" {
				edge.IPAddress = &meta.IP
			}
			if meta.MAC != "" {
				edge.MACAddress = &meta.MAC
			}
			hw := meta.HardwareRev
			if hw == "" {
				hw = meta.HW
			}
			if hw != "" {
				edge.HardwareRev = &hw
			}
		}
	}
	c.Runtime = &ControllerRuntime{Edge: edge}
}

type CreateControllerTypeInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type UpdateControllerTypeInput struct {
	Name        *string         `json:"name"`
	Description optional.String `json:"description"`
}

type CreateControllerInput struct {
	Code        *string `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	TypeID      *string `json:"type_id"`
	ZoneID      *string `json:"zone_id"`
	Protocol       *string `json:"protocol"`
	IsEnabled      *bool   `json:"is_enabled"`
	SimulationMode *bool   `json:"simulation_mode"`
	Metadata       *string `json:"metadata"`
}

type UpdateControllerInput struct {
	Name        *string         `json:"name"`
	Description optional.String `json:"description"`
	TypeID      optional.String `json:"type_id"`
	ZoneID         optional.String `json:"zone_id"`
	IsEnabled      *bool           `json:"is_enabled"`
	SimulationMode *bool           `json:"simulation_mode"`
	Metadata       *string         `json:"metadata"`
}

type ControllerOrderItem struct {
	ID           string             `json:"id"`
	Code         string             `json:"code"`
	Name         string             `json:"name"`
	IsEnabled      bool               `json:"is_enabled"`
	IsOnline       bool               `json:"is_online"`
	SimulationMode bool               `json:"simulation_mode"`
	DisplayOrder   int                `json:"display_order"`
	Type         *ControllerTypeRef `json:"type,omitempty"`
	Zone         *ControllerZoneRef `json:"zone,omitempty"`
}

type UpdateControllerOrderInput struct {
	ControllerIDs []string `json:"controller_ids"`
}

// PairingRequest represents an ephemeral pairing handshake session in RAM.
type PairingRequest struct {
	ID              string        `json:"id"`
	DeviceID        string        `json:"device_id"`
	MACAddress      string        `json:"mac_address,omitempty"`
	FirmwareVersion string        `json:"firmware_version,omitempty"`
	HardwareRev     string        `json:"hardware_rev,omitempty"`
	ClientIP        string        `json:"client_ip,omitempty"`
	Ticket          string        `json:"-"`
	CSRNonce        string        `json:"-"`
	Status          string        `json:"status"` // pending, approved_waiting_csr, cert_issued, active, rejected, cancelled, expired
	ControllerID    string        `json:"controller_id,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	LastSeenAt      time.Time     `json:"last_seen_at"`
	ExpiresAt       time.Time     `json:"expires_at"`
	NotifyCh        chan struct{} `json:"-"`
}

type PairingRequestItem struct {
	ID              string  `json:"id"`
	DeviceID        string  `json:"device_id"`
	FirmwareVersion *string `json:"firmware_version,omitempty"`
	Status          string  `json:"status"`
	ClientIP        *string `json:"client_ip,omitempty"`
	ExpiresAt       string  `json:"expires_at"`
	ControllerID    *string `json:"controller_id,omitempty"`
}

type ApprovePairingInput struct {
	Mode         string  `json:"mode"` // "create" or "existing"
	Name         *string `json:"name"`
	Code         *string `json:"code"`
	TypeID       *string `json:"type_id"`
	ZoneID       *string `json:"zone_id"`
	IsEnabled    *bool   `json:"is_enabled"`
	ControllerID *string `json:"controller_id"`
}
