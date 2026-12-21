package metrics

import (
	"compress/gzip"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	psnet "github.com/shirou/gopsutil/v4/net"
)

const (
	dbSampleMaxBytes int64 = 512 * 1024
	dbGzipCacheTTL         = 5 * time.Minute
)

// Collector thu thập các chỉ số phần cứng và hệ thống.
type Collector struct {
	dataDir   string
	dbPath    string
	startedAt time.Time

	netMu    sync.Mutex
	prevTime time.Time
	prevRx   uint64
	prevTx   uint64

	dbMu              sync.Mutex
	dbCacheKey        string
	dbCacheAt         time.Time
	dbCachedGzipBytes uint64
	dbCachedRatio     float64
}

func NewCollector(dataDir, dbPath string) *Collector {
	return &Collector{
		dataDir:   dataDir,
		dbPath:    dbPath,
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

type countingWriter struct {
	n uint64
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.n += uint64(len(p))
	return len(p), nil
}

func statFileSizeAndMod(path string) (int64, int64) {
	if path == "" {
		return 0, 0
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, 0
	}
	return info.Size(), info.ModTime().UnixNano()
}

func clampGzipEstimate(val float64, total uint64) uint64 {
	if total == 0 {
		return 0
	}
	rounded := uint64(math.Round(val))
	if rounded < 1 {
		return 1
	}
	if rounded > total {
		return total
	}
	return rounded
}

func writeFileOrSample(w io.Writer, path string, size, budget int64) int64 {
	if size <= 0 || budget <= 0 {
		return 0
	}
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	if size <= budget {
		n, _ := io.CopyBuffer(w, f, make([]byte, 32*1024))
		return n
	}

	chunk := budget / 3
	if chunk <= 0 {
		n, _ := io.CopyN(w, f, budget)
		return n
	}

	offsets := [3]int64{
		0,
		(size - chunk) / 2,
		size - chunk,
	}
	var written int64
	buf := make([]byte, 32*1024)
	for _, off := range offsets {
		if off < 0 {
			off = 0
		}
		sr := io.NewSectionReader(f, off, chunk)
		n, _ := io.CopyBuffer(w, sr, buf)
		written += n
	}
	return written
}

func estimateDatabaseGzipBytes(dbPath string, dbSize int64) uint64 {
	if dbSize <= 0 {
		return 0
	}

	var cw countingWriter
	gz := gzip.NewWriter(&cw)

	budget := dbSize
	if dbSize > dbSampleMaxBytes {
		budget = dbSampleMaxBytes
	}
	sampled := writeFileOrSample(gz, dbPath, dbSize, budget)

	if err := gz.Close(); err != nil {
		return clampGzipEstimate(float64(dbSize)*0.25, uint64(dbSize))
	}

	if sampled <= 0 {
		return clampGzipEstimate(float64(dbSize)*0.25, uint64(dbSize))
	}
	if dbSize <= dbSampleMaxBytes && sampled == dbSize {
		return cw.n
	}
	return clampGzipEstimate(float64(cw.n)*(float64(dbSize)/float64(sampled)), uint64(dbSize))
}

// CollectDatabase đo dung lượng file DB và ước lượng kích thước sau nén .gz.
// Không cộng -wal vì WAL là nhật ký frame ghi đè tuần tự, không phản ánh dung lượng thực tế của DB.
func (c *Collector) CollectDatabase() DatabaseMetrics {
	if c.dbPath == "" {
		return DatabaseMetrics{}
	}

	dbSize, dbMod := statFileSizeAndMod(c.dbPath)
	if dbSize <= 0 {
		return DatabaseMetrics{}
	}

	totalSize := uint64(dbSize)
	cacheKey := fmt.Sprintf("%d:%d", dbSize, dbMod)

	c.dbMu.Lock()
	if !c.dbCacheAt.IsZero() && cacheKey == c.dbCacheKey {
		est := c.dbCachedGzipBytes
		c.dbMu.Unlock()
		return DatabaseMetrics{
			SizeBytes:          totalSize,
			EstimatedGzipBytes: est,
		}
	}
	if !c.dbCacheAt.IsZero() && time.Since(c.dbCacheAt) < dbGzipCacheTTL && c.dbCachedRatio > 0 {
		est := clampGzipEstimate(float64(totalSize)*c.dbCachedRatio, totalSize)
		c.dbMu.Unlock()
		return DatabaseMetrics{
			SizeBytes:          totalSize,
			EstimatedGzipBytes: est,
		}
	}
	c.dbMu.Unlock()

	est := estimateDatabaseGzipBytes(c.dbPath, dbSize)

	c.dbMu.Lock()
	c.dbCacheKey = cacheKey
	c.dbCacheAt = time.Now()
	c.dbCachedGzipBytes = est
	c.dbCachedRatio = float64(est) / float64(totalSize)
	c.dbMu.Unlock()

	return DatabaseMetrics{
		SizeBytes:          totalSize,
		EstimatedGzipBytes: est,
	}
}

// CollectSnapshot tổng hợp toàn bộ chỉ số.
func (c *Collector) CollectSnapshot(evaluator *Evaluator) Snapshot {
	cpuMetric := c.CollectCPU()
	memMetric := c.CollectMemory()
	diskMetric := c.CollectDisk()
	netMetric := c.CollectNetwork()
	sysMetric := c.CollectSystem()
	dbMetric := c.CollectDatabase()

	health := evaluator.Evaluate(cpuMetric.Percent, memMetric.Percent, diskMetric.Percent, sysMetric.UptimeSec)

	return Snapshot{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Health:      health,
		CPU:         cpuMetric,
		Memory:      memMetric,
		Disk:        diskMetric,
		Network:     netMetric,
		System:      sysMetric,
		Database:    dbMetric,
	}
}
