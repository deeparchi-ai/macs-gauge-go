package gauge

import (
	"math"
	"testing"
	"time"
)

func TestMetricType_String(t *testing.T) {
	tests := []struct {
		mt   MetricType
		want string
	}{
		{MetricLatencyP50, "latency-p50"},
		{MetricLatencyP95, "latency-p95"},
		{MetricLatencyP99, "latency-p99"},
		{MetricTokenRate, "token-rate"},
		{MetricVendorHealth, "vendor-health"},
		{MetricSuccessRate, "success-rate"},
		{MetricLinkQuality, "link-quality"},
	}
	for _, tt := range tests {
		if got := tt.mt.String(); got != tt.want {
			t.Errorf("MetricType(%d).String() = %q, want %q", tt.mt, got, tt.want)
		}
	}
}

func TestRegistry_AddAndCount(t *testing.T) {
	r := NewRegistry()
	if r.Count() != 0 {
		t.Error("new registry should be empty")
	}

	r.Add(Metric{Name: "latency", Type: MetricLatencyP50, Value: 0.5, Source: "agent-a", Timestamp: time.Now()})
	r.Add(Metric{Name: "latency", Type: MetricLatencyP50, Value: 0.6, Source: "agent-a", Timestamp: time.Now()})
	if r.Count() != 2 {
		t.Errorf("expected 2 metrics, got %d", r.Count())
	}
}

func TestRegistry_Query(t *testing.T) {
	r := NewRegistry()
	now := time.Now()

	r.Add(Metric{Name: "health", Type: MetricVendorHealth, Value: 0.99, Source: "anthropic", Timestamp: now})
	r.Add(Metric{Name: "latency", Type: MetricLatencyP99, Value: 1.2, Source: "agent-b", Timestamp: now})

	results := r.Query(MetricVendorHealth, time.Hour)
	if len(results) != 1 {
		t.Errorf("expected 1 vendor health metric, got %d", len(results))
	}
	if results[0].Value != 0.99 {
		t.Errorf("expected value 0.99, got %f", results[0].Value)
	}
}

func TestRegistry_QueryBySource(t *testing.T) {
	r := NewRegistry()
	r.Add(Metric{Name: "latency", Type: MetricLatencyP50, Value: 0.3, Source: "agent-a", Timestamp: time.Now()})
	r.Add(Metric{Name: "latency", Type: MetricLatencyP50, Value: 0.9, Source: "agent-b", Timestamp: time.Now()})
	r.Add(Metric{Name: "latency", Type: MetricLatencyP50, Value: 0.5, Source: "agent-a", Timestamp: time.Now()})

	results := r.QueryBySource("agent-a", time.Hour)
	if len(results) != 2 {
		t.Errorf("expected 2 metrics from agent-a, got %d", len(results))
	}
}

func TestSummarize_Basic(t *testing.T) {
	now := time.Now()
	metrics := []Metric{
		{Name: "a", Type: MetricLatencyP50, Value: 0.1, Source: "s", Timestamp: now},
		{Name: "b", Type: MetricLatencyP50, Value: 0.2, Source: "s", Timestamp: now},
		{Name: "c", Type: MetricLatencyP50, Value: 0.3, Source: "s", Timestamp: now},
		{Name: "d", Type: MetricLatencyP50, Value: 0.4, Source: "s", Timestamp: now},
		{Name: "e", Type: MetricLatencyP50, Value: 0.5, Source: "s", Timestamp: now},
	}

	s := Summarize(metrics)
	if s.Count != 5 {
		t.Errorf("expected 5, got %d", s.Count)
	}
	if s.Avg != 0.3 {
		t.Errorf("expected avg 0.3, got %f", s.Avg)
	}
	if s.Min != 0.1 {
		t.Errorf("expected min 0.1, got %f", s.Min)
	}
	if s.Max != 0.5 {
		t.Errorf("expected max 0.5, got %f", s.Max)
	}
	if s.P50 != 0.3 {
		t.Errorf("expected p50 0.3, got %f", s.P50)
	}
}

func TestSummarize_Empty(t *testing.T) {
	s := Summarize(nil)
	if s.Count != 0 {
		t.Error("empty summary should have count 0")
	}
}

func TestSummarize_Single(t *testing.T) {
	metrics := []Metric{{Name: "a", Type: MetricLatencyP50, Value: 0.7, Source: "s", Timestamp: time.Now()}}
	s := Summarize(metrics)
	if s.Count != 1 {
		t.Errorf("expected 1, got %d", s.Count)
	}
	if s.Avg != 0.7 || s.P50 != 0.7 || s.P95 != 0.7 || s.P99 != 0.7 {
		t.Error("single-value all percentiles should equal the value")
	}
}

func TestAlertChecker_NoAlerts(t *testing.T) {
	r := NewRegistry()
	ac := NewAlertChecker([]AlertThreshold{
		{Name: "high-latency", MetricType: MetricLatencyP99, Op: OpGT, Value: 5.0, Window: time.Hour},
	})

	r.Add(Metric{Name: "a", Type: MetricLatencyP99, Value: 1.0, Source: "s", Timestamp: time.Now()})
	alerts := ac.Check(r)
	if len(alerts) != 0 {
		t.Errorf("expected 0 alerts, got %d", len(alerts))
	}
}

func TestAlertChecker_Triggers(t *testing.T) {
	r := NewRegistry()
	ac := NewAlertChecker([]AlertThreshold{
		{Name: "high-latency", MetricType: MetricLatencyP99, Op: OpGT, Value: 3.0, Window: time.Hour},
		{Name: "low-health", MetricType: MetricVendorHealth, Op: OpLT, Value: 0.5, Window: time.Hour},
	})

	r.Add(Metric{Name: "a", Type: MetricLatencyP99, Value: 5.0, Source: "s", Timestamp: time.Now()})
	r.Add(Metric{Name: "b", Type: MetricVendorHealth, Value: 0.3, Source: "s", Timestamp: time.Now()})

	alerts := ac.Check(r)
	if len(alerts) != 2 {
		t.Errorf("expected 2 alerts, got %d", len(alerts))
	}
}

func TestAlertChecker_EmptyRegistry(t *testing.T) {
	r := NewRegistry()
	ac := NewAlertChecker([]AlertThreshold{
		{Name: "test", MetricType: MetricLatencyP99, Op: OpGT, Value: 1.0, Window: time.Hour},
	})
	alerts := ac.Check(r)
	if len(alerts) != 0 {
		t.Errorf("expected 0 alerts for empty registry, got %d", len(alerts))
	}
}

func TestCrossVendorCorrelation_High(t *testing.T) {
	cvc := NewCrossVendorCorrelation(0.7)
	// Two streams that move together → high correlation
	streams := []VendorStream{
		{Vendor: "anthropic", Metrics: []float64{0.9, 0.8, 0.7, 0.6, 0.5}},
		{Vendor: "deepseek", Metrics: []float64{0.88, 0.82, 0.72, 0.62, 0.52}},
	}
	result := cvc.Analyze(streams)
	if !result.IsCorrelated {
		t.Errorf("expected correlated (r=%.3f, threshold=%.1f)", result.Score, cvc.Threshold)
	}
}

func TestCrossVendorCorrelation_Low(t *testing.T) {
	cvc := NewCrossVendorCorrelation(0.7)
	// Independent streams → low correlation
	streams := []VendorStream{
		{Vendor: "anthropic", Metrics: []float64{0.9, 0.9, 0.9, 0.9, 0.9}},
		{Vendor: "deepseek", Metrics: []float64{0.1, 0.9, 0.1, 0.9, 0.1}},
	}
	result := cvc.Analyze(streams)
	// Constant stream has zero variance → pearson returns 0
	if result.IsCorrelated {
		t.Errorf("expected not correlated (r=%.3f)", result.Score)
	}
}

func TestCrossVendorCorrelation_InsufficientVendors(t *testing.T) {
	cvc := NewCrossVendorCorrelation(0.7)
	streams := []VendorStream{
		{Vendor: "anthropic", Metrics: []float64{0.9, 0.8}},
	}
	result := cvc.Analyze(streams)
	if result.Recommendation != "insufficient vendors for correlation analysis" {
		t.Errorf("expected insufficient vendors message, got: %s", result.Recommendation)
	}
}

func TestPearson_PerfectPositive(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{2, 4, 6, 8, 10} // y = 2x
	r := pearson(x, y)
	if math.Abs(r-1.0) > 0.001 {
		t.Errorf("expected r ~1.0, got %f", r)
	}
}

func TestPearson_PerfectNegative(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{10, 8, 6, 4, 2} // y = 12 - 2x
	r := pearson(x, y)
	if math.Abs(r+1.0) > 0.001 {
		t.Errorf("expected r ~-1.0, got %f", r)
	}
}

func TestPearson_DifferentLength(t *testing.T) {
	r := pearson([]float64{1, 2, 3}, []float64{1, 2})
	if r != 0 {
		t.Errorf("expected 0 for unequal length, got %f", r)
	}
}

func TestMetricSummary_Percentiles(t *testing.T) {
	now := time.Now()
	// 100 values from 1 to 100
	metrics := make([]Metric, 100)
	for i := 0; i < 100; i++ {
		metrics[i] = Metric{Name: "x", Type: MetricLatencyP50, Value: float64(i + 1), Source: "s", Timestamp: now}
	}
	s := Summarize(metrics)
	if s.P50 < 50 || s.P50 > 51 {
		t.Errorf("expected p50 ~50.5, got %f", s.P50)
	}
	if s.P95 < 95 || s.P95 > 96 {
		t.Errorf("expected p95 ~95.05, got %f", s.P95)
	}
}

func TestAlertOp_String(t *testing.T) {
	if OpGT.String() != ">" {
		t.Errorf("OpGT = %q", OpGT.String())
	}
	if OpLT.String() != "<" {
		t.Errorf("OpLT = %q", OpLT.String())
	}
}
