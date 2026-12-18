//go:build !linux

package metrics

// readCgroupMemory fallback trả về false trên các OS không phải Linux (macOS, Windows).
func readCgroupMemory() (uint64, uint64, bool) {
	return 0, 0, false
}
