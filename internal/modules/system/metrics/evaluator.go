package metrics

import (
	"math"
	"runtime"
)

// Evaluator tính toán điểm sức khoẻ tổng thể của node (0 - 100%).
type Evaluator struct{}

func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

func (e *Evaluator) Evaluate(cpuVal, memVal, diskVal float64, uptimeSec int64) HealthMetrics {
	cpuScore := scoreThreshold(cpuVal, 70, 85, 95)
	memScore := scoreThreshold(memVal, 70, 85, 95)
	diskScore := scoreThreshold(diskVal, 70, 80, 90)

	resourceScore := cpuScore*0.40 + memScore*0.40 + diskScore*0.20

	workloadScore := 100.0
	if cpuVal > 90 || memVal > 90 {
		workloadScore = 60.0
	} else if cpuVal > 80 || memVal > 80 {
		workloadScore = 80.0
	}

	var reliabilityScore float64
	switch {
	case uptimeSec >= 2*3600:
		reliabilityScore = 100.0
	case uptimeSec >= 30*60:
		reliabilityScore = 90.0
	case uptimeSec >= 5*60:
		reliabilityScore = 80.0
	default:
		reliabilityScore = 70.0
	}

	goroutines := runtime.NumGoroutine()
	var runtimeScore float64
	switch {
	case goroutines < 200:
		runtimeScore = 100.0
	case goroutines < 500:
		runtimeScore = 80.0
	case goroutines < 1000:
		runtimeScore = 60.0
	default:
		runtimeScore = 30.0
	}

	total := resourceScore*0.35 + workloadScore*0.30 + reliabilityScore*0.25 + runtimeScore*0.10
	total = math.Max(0, math.Min(100, total))
	score := int(math.Round(total))

	status := resolveHealthStatus(score)
	return HealthMetrics{
		Score:  score,
		Status: status,
	}
}

func scoreThreshold(val, t1, t2, t3 float64) float64 {
	switch {
	case val < t1:
		return 100.0
	case val < t2:
		return 70.0
	case val < t3:
		return 40.0
	default:
		return 10.0
	}
}

func resolveHealthStatus(score int) string {
	switch {
	case score >= 90:
		return "excellent"
	case score >= 80:
		return "stable"
	case score >= 65:
		return "warning"
	case score >= 50:
		return "degraded"
	default:
		return "critical"
	}
}
