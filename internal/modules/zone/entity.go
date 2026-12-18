package zone

import "github.com/kansoft-cloud/aenode/internal/platform/optional"

type ZoneType struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  *string `json:"description,omitempty"`
	DisplayOrder int     `json:"display_order"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

type ZoneRelatedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Zone struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Description  *string         `json:"description,omitempty"`
	TypeID       *string         `json:"type_id,omitempty"`
	Type         *ZoneRelatedRef `json:"type,omitempty"`
	ParentID     *string         `json:"parent_id,omitempty"`
	Parent       *ZoneRelatedRef `json:"parent,omitempty"`
	DisplayOrder int             `json:"display_order"`
	ChildCount   int             `json:"child_count"`
	DeviceCount  int             `json:"device_count"`
	Breadcrumbs  []ZoneRelatedRef `json:"breadcrumbs,omitempty"`
	Metadata     *string         `json:"metadata,omitempty"`
	CreatedAt    string          `json:"created_at"`
	UpdatedAt    string          `json:"updated_at"`
}

type ZoneOrderItem struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	TypeID       *string         `json:"type_id,omitempty"`
	Type         *ZoneRelatedRef `json:"type,omitempty"`
	ParentID     *string         `json:"parent_id,omitempty"`
	DisplayOrder int             `json:"display_order"`
	ChildCount   int             `json:"child_count"`
	DeviceCount  int             `json:"device_count"`
}

type ZoneOrderInputItem struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parent_id"`
}

type UpdateZoneOrderInput struct {
	Items []ZoneOrderInputItem `json:"items"`
}

type ParentZoneItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreateZoneTypeInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type UpdateZoneTypeInput struct {
	Name        *string         `json:"name"`
	Description optional.String `json:"description"`
}

type CreateZoneInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	TypeID      *string `json:"type_id"`
	ParentID    *string `json:"parent_id"`
}

type UpdateZoneInput struct {
	Name        *string         `json:"name"`
	Description optional.String `json:"description"`
	TypeID      optional.String `json:"type_id"`
	ParentID    optional.String `json:"parent_id"`
}
