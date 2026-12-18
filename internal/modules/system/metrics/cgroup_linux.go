//go:build linux

package metrics

import (
	"os"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v4/mem"
)

// readCgroupMemory kiểm tra xem container cgroups v2 hoặc v1 có thông số RAM không.
// Trả về (usedBytes, totalBytes, true) nếu có giới hạn hợp lệ hoặc đọc được mức sử dụng hiện tại.
func readCgroupMemory() (uint64, uint64, bool) {
	// 1. Kiểm tra cgroups v2
	if _, err := os.Stat("/sys/fs/cgroup/cgroup.controllers"); err == nil {
		currData, errCurr := os.ReadFile("/sys/fs/cgroup/memory.current")
		if errCurr == nil {
			if currBytes, err := strconv.ParseUint(strings.TrimSpace(string(currData)), 10, 64); err == nil && currBytes > 0 {
				var maxBytes uint64
				maxData, errMax := os.ReadFile("/sys/fs/cgroup/memory.max")
				if errMax == nil {
					maxStr := strings.TrimSpace(string(maxData))
					if maxStr != "" && maxStr != "max" {
						maxBytes, _ = strconv.ParseUint(maxStr, 10, 64)
					}
				}
				if maxBytes == 0 {
					if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
						maxBytes = vm.Total
					}
				}
				if maxBytes > 0 {
					return currBytes, maxBytes, true
				}
			}
		}
	}

	// 2. Kiểm tra cgroups v1
	usageData, errUsage := os.ReadFile("/sys/fs/cgroup/memory/memory.usage_in_bytes")
	if errUsage == nil {
		if usageBytes, err := strconv.ParseUint(strings.TrimSpace(string(usageData)), 10, 64); err == nil && usageBytes > 0 {
			var limitBytes uint64
			limitData, errLimit := os.ReadFile("/sys/fs/cgroup/memory/memory.limit_in_bytes")
			if errLimit == nil {
				if parsed, err := strconv.ParseUint(strings.TrimSpace(string(limitData)), 10, 64); err == nil && parsed < (1<<60) {
					limitBytes = parsed
				}
			}
			if limitBytes == 0 {
				if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
					limitBytes = vm.Total
				}
			}
			if limitBytes > 0 {
				return usageBytes, limitBytes, true
			}
		}
	}

	return 0, 0, false
}
