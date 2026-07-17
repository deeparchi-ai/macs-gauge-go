package gauge

import (
	"fmt"
	"time"
)

// AlertOp is the comparison operator for an alert threshold.
type AlertOp int

const (
	OpGT AlertOp = iota // greater than
	OpLT                 // less than
)

func (op AlertOp) String() string {
	switch op {
	case OpGT:
		return ">"
	case OpLT:
		return "<"
	default:
		return "?"
	}
}

// AlertThreshold defines a condition that triggers an alert.
type AlertThreshold struct {
	Name       string
	MetricType MetricType
	Op         AlertOp
	Value      float64
	Window     time.Duration
}

// Alert is a triggered threshold with context.
type Alert struct {
	ThresholdName string
	MetricType    MetricType
	Description   string
	CurrentValue  float64
	Threshold     float64
	TriggeredAt   time.Time
}

// AlertChecker evaluates thresholds against a metric registry.
type AlertChecker struct {
	thresholds []AlertThreshold
}

// NewAlertChecker creates an alert checker with the given thresholds.
func NewAlertChecker(thresholds []AlertThreshold) *AlertChecker {
	return &AlertChecker{thresholds: thresholds}
}

// Check evaluates all thresholds and returns triggered alerts.
func (ac *AlertChecker) Check(registry *MetricRegistry) []Alert {
	var alerts []Alert
	now := time.Now()

	for _, th := range ac.thresholds {
		summary := registry.Aggregate(th.MetricType, th.Window)
		if summary.Count == 0 {
			continue
		}

		var currentValue float64
		switch th.MetricType {
		case MetricLatencyP95:
			currentValue = summary.P95
		case MetricLatencyP99:
			currentValue = summary.P99
		case MetricVendorHealth, MetricSuccessRate, MetricLinkQuality:
			currentValue = summary.Avg
		default:
			currentValue = summary.Avg
		}

		triggered := false
		switch th.Op {
		case OpGT:
			triggered = currentValue > th.Value
		case OpLT:
			triggered = currentValue < th.Value
		}

		if triggered {
			alerts = append(alerts, Alert{
				ThresholdName: th.Name,
				MetricType:    th.MetricType,
				Description:   fmt.Sprintf("%s %s %.3f (current: %.3f)", th.MetricType, th.Op, th.Value, currentValue),
				CurrentValue:  currentValue,
				Threshold:     th.Value,
				TriggeredAt:   now,
			})
		}
	}

	return alerts
}
