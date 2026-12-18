package metrics

import (
	"math"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	psnet "github.com/shirou/gopsutil/v4/net"
)

// Collector thu thập các chỉ số phần cứng và hệ thống.
type Collector struct {
	dataDir   string
	startedAt time.Time

	netMu    sync.Mutex
	prevTime time.Time
	prevRx   uint64
	prevTx   uint64
}

func NewCollector(dataDir string) *Collector {
	return &Collector{
		dataDir:   dataDir,
		startedAt: time.Now(),
	}
}

// CollectCPU lấy tỷ lệ % sử dụng CPU.
func (c *Collector) CollectCPU() CPUMetrics {
	percentages, err := cpu.Percent(0, false)
	if err != nil || len(percentages) == 0 {
		return CPUMetrics{Percent: 0.0}
	}
	val := math.Round(percentages[0]*10) / 10
	return CPUMetrics{Percent: val}
}

// CollectMemory lấy RAM sử dụng (ưu tiên container cgroups, fallback system-wide).
func (c *Collector) CollectMemory() MemoryMetrics {
	if used, total, ok := readCgroupMemory(); ok && total > 0 {
		pct := math.Round((float64(used)/float64(total))*1000) / 10
		return MemoryMetrics{
			UsedBytes:  used,
			TotalBytes: total,
			Percent:    pct,
		}
	}

	vm, err := mem.VirtualMemory()
	if err != nil || vm == nil {
		return MemoryMetrics{}
	}

	pct := math.Round(vm.UsedPercent*10) / 10
	return MemoryMetrics{
		UsedBytes:  vm.Used,
		TotalBytes: vm.Total,
		Percent:    pct,
	}
}

// CollectDisk lấy thông số ổ cứng tại phân vùng chứa DataDir.
func (c *Collector) CollectDisk() DiskMetrics {
	path := c.dataDir
	if path == "" {
		path = "."
	}

	du, err := disk.Usage(path)
	if err != nil {
		du, err = disk.Usage("/")
	}
	if err != nil || du == nil {
		return DiskMetrics{}
	}

	pct := math.Round(du.UsedPercent*10) / 10
	return DiskMetrics{
		UsedBytes:  du.Used,
		TotalBytes: du.Total,
		Percent:    pct,
	}
}

// CollectNetwork tính toán tốc độ truyền nhận mạng (Bytes/sec) trên các interface vật lý.
func (c *Collector) CollectNetwork() NetworkMetrics {
	counters, err := psnet.IOCounters(true)
	if err != nil {
		return NetworkMetrics{}
	}

	var currentRx, currentTx uint64
	for _, iface := range counters {
		name := strings.ToLower(iface.Name)
		if strings.HasPrefix(name, "lo") {
			continue // Bỏ qua loopback nội bộ
		}
		currentRx += iface.BytesRecv
		currentTx += iface.BytesSent
	}

	c.netMu.Lock()
	defer c.netMu.Unlock()

	now := time.Now()
	if c.prevTime.IsZero() || (c.prevRx == 0 && c.prevTx == 0) {
		c.prevTime = now
		c.prevRx = currentRx
		c.prevTx = currentTx
		return NetworkMetrics{}
	}

	elapsed := now.Sub(c.prevTime).Seconds()
	c.prevTime = now

	if elapsed <= 0 {
		return NetworkMetrics{}
	}

	var rxRate, txRate uint64
	if currentRx >= c.prevRx {
		rxRate = uint64(float64(currentRx-c.prevRx) / elapsed)
	}
	if currentTx >= c.prevTx {
		txRate = uint64(float64(currentTx-c.prevTx) / elapsed)
	}

	c.prevRx = currentRx
	c.prevTx = currentTx

	return NetworkMetrics{
		RxBytesPerSec: rxRate,
		TxBytesPerSec: txRate,
	}
}

// CollectSystem lấy uptime hệ thống.
func (c *Collector) CollectSystem() SystemInfoMetrics {
	uptime := int64(time.Since(c.startedAt).Seconds())
	return SystemInfoMetrics{
		UptimeSec: uptime,
	}
}

// CollectSnapshot tổng hợp toàn bộ chỉ số.
func (c *Collector) CollectSnapshot(evaluator *Evaluator) Snapshot {
	cpuMetric := c.CollectCPU()
	memMetric := c.CollectMemory()
	diskMetric := c.CollectDisk()
	netMetric := c.CollectNetwork()
	sysMetric := c.CollectSystem()

	health := evaluator.Evaluate(cpuMetric.Percent, memMetric.Percent, diskMetric.Percent, sysMetric.UptimeSec)

	return Snapshot{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Health:      health,
		CPU:         cpuMetric,
		Memory:      memMetric,
		Disk:        diskMetric,
		Network:     netMetric,
		System:      sysMetric,
	}
}
