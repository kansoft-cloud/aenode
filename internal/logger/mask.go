package logger

import (
	"encoding/json"
	"regexp"
	"strings"
)

var sensitiveTokens = []string{
	"password",
	"passwd",
	"pwd",
	"secret",
	"token",
	"api_key",
	"api-key",
	"apikey",
	"authorization",
	"cookie",
	"private_key",
	"credential",
	"jwt",
	"pin",
}

var fallbackRegex = regexp.MustCompile(`(?i)(password|passwd|pwd|secret|token|api_key|api-key|apikey|authorization|cookie|private_key|credential|jwt|pin)\s*[:=]\s*["']?([^"',\s}]+)["']?`)

// IsSensitiveKey kiểm tra key có phải thông tin nhạy cảm.
func IsSensitiveKey(key string) bool {
	lk := strings.ToLower(strings.TrimSpace(key))
	for _, s := range sensitiveTokens {
		if strings.Contains(lk, s) {
			return true
		}
	}
	return false
}

// MaskJSON đệ quy che các field nhạy cảm trong JSON thành "***".
func MaskJSON(data []byte) []byte {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return data
	}

	var parsed any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return fallbackRegex.ReplaceAll(data, []byte(`$1:"***"`))
	}

	masked := maskAny(parsed)
	out, err := json.Marshal(masked)
	if err != nil {
		return data
	}
	return out
}

func maskAny(v any) any {
	switch val := v.(type) {
	case map[string]any:
		res := make(map[string]any, len(val))
		for k, item := range val {
			if IsSensitiveKey(k) {
				switch item.(type) {
				case map[string]any, []any:
					res[k] = maskAny(item)
				default:
					res[k] = "***"
				}
			} else {
				res[k] = maskAny(item)
			}
		}
		return res
	case []any:
		res := make([]any, len(val))
		for i, item := range val {
			res[i] = maskAny(item)
		}
		return res
	default:
		return val
	}
}
