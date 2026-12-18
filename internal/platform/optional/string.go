package optional

import (
	"bytes"
	"encoding/json"
	"strings"
)

// String distinguishes an omitted JSON field (Set == false) from an explicit null or string value.
type String struct {
	Set   bool
	Value *string
}

func (s *String) UnmarshalJSON(data []byte) error {
	s.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		s.Value = nil
		return nil
	}
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	s.Value = &v
	return nil
}

// TrimmedPtr returns nil when Value is nil or whitespace-only, otherwise a pointer to the trimmed string.
func (s String) TrimmedPtr() *string {
	if s.Value == nil {
		return nil
	}
	v := strings.TrimSpace(*s.Value)
	if v == "" {
		return nil
	}
	return &v
}
