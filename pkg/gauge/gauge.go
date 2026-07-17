// Package gauge — MACS §9 Performance Metrics
//
// Gauge measures agent latency, token consumption, vendor health, and
// cross-vendor correlation. It feeds metric data to Warden (§12) for
// automated recovery and to Chronicle (§4) for audit trail.
//
// Key design: cross-vendor correlation detects when all three XVal
// models degrade together — indicating an external cause rather than
// a vendor-specific problem.
package gauge

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// MetricType classifies what is being measured.
type MetricType int

const (
	MetricLatencyP50  MetricType = iota // response time median
	MetricLatencyP95                    // response time 95th percentile
	MetricLatencyP99                    // response time 99th percentile
	MetricTokenRate                     // tokens consumed per second
	MetricVendorHealth                  // API success rate 0-1
	MetricSuccessRate                   // task completion rate 0-1
	MetricLinkQuality                   // network link health 0-1
)

func (mt MetricType) String() string {
	switch mt {
	case MetricLatencyP50:
		return "latency-p50"
	case MetricLatencyP95:
		return "latency-p95"
	case MetricLatencyP99:
		return "latency-p99"
	case MetricTokenRate:
		return "token-rate"
	case MetricVendorHealth:
		return "vendor-health"
	case MetricSuccessRate:
		return "success-rate"
	case MetricLinkQuality:
		return "link-quality"
	default:
		return fmt.Sprintf("unknown-metric(%d)", mt)
	}
}

// Metric is a single measurement data point.
type Metric struct {
	Name      string
	Type      MetricType
	Value     float64
	Timestamp time.Time
	Tags      map[string]string
	Source    string // agent or subsystem name
}

// MetricRegistry collects, queries, and aggregates metric data points.
type MetricRegistry struct {
	mu      sync.RWMutex
	metrics []Metric
}

// NewRegistry creates an empty metric registry.
func NewRegistry() *MetricRegistry {
	return &MetricRegistry{
		metrics: make([]Metric, 0),
	}
}

// Add records a new metric data point.
func (r *MetricRegistry) Add(m Metric) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.metrics = append(r.metrics, m)
}

// Query returns metrics matching a type within a time window.
func (r *MetricRegistry) Query(mt MetricType, window time.Duration) []Metric {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cutoff := time.Now().Add(-window)
	var results []Metric
	for _, m := range r.metrics {
		if m.Type == mt && m.Timestamp.After(cutoff) {
			results = append(results, m)
		}
	}
	return results
}

// QueryBySource returns metrics from a specific source within a time window.
func (r *MetricRegistry) QueryBySource(source string, window time.Duration) []Metric {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cutoff := time.Now().Add(-window)
	var results []Metric
	for _, m := range r.metrics {
		if m.Source == source && m.Timestamp.After(cutoff) {
			results = append(results, m)
		}
	}
	return results
}

// Aggregate computes summary statistics for a metric type within a window.
func (r *MetricRegistry) Aggregate(mt MetricType, window time.Duration) MetricSummary {
	metrics := r.Query(mt, window)
	return Summarize(metrics)
}

// Count returns total metrics stored.
func (r *MetricRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.metrics)
}

// MetricSummary holds aggregate statistics of a metric series.
type MetricSummary struct {
	Count  int
	Avg    float64
	Min    float64
	Max    float64
	P50    float64
	P95    float64
	P99    float64
}

// Summarize computes percentile statistics from a slice of metrics.
// Returns zero-value MetricSummary with Count=0 if input is empty.
func Summarize(metrics []Metric) MetricSummary {
	n := len(metrics)
	if n == 0 {
		return MetricSummary{Count: 0}
	}

	values := make([]float64, n)
	sum := 0.0
	min := math.MaxFloat64
	max := -math.MaxFloat64
	for i, m := range metrics {
		v := m.Value
		values[i] = v
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}

	sort.Float64s(values)

	return MetricSummary{
		Count: n,
		Avg:   sum / float64(n),
		Min:   min,
		Max:   max,
		P50:   percentile(values, 0.50),
		P95:   percentile(values, 0.95),
		P99:   percentile(values, 0.99),
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := p * float64(len(sorted)-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return sorted[lo]
	}
	frac := idx - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}
