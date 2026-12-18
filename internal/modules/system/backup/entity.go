package backup

import "time"

type ExportResult struct {
	FileName            string    `json:"file_name"`
	SizeBytes           int64     `json:"size_bytes"`
	CompressedSizeBytes int64     `json:"compressed_size_bytes"`
	SHA256              string    `json:"sha256"`
	CreatedAt           time.Time `json:"created_at"`
}
