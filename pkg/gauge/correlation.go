package gauge

import (
	"math"
)

// CrossVendorCorrelation detects when multiple vendor metrics degrade together.
//
// The "两地三中心" model relies on vendor diversity: if all three XVal vendor
// models degrade simultaneously, the cause is likely an external issue (network
// outage, cloud provider failure) rather than a vendor-specific problem.
// A high correlation score (close to 1.0) means vendors are degrading in lockstep.
type CrossVendorCorrelation struct {
	Threshold float64 // correlation above this triggers alert (default 0.7)
}

// NewCrossVendorCorrelation creates a correlation detector with a threshold.
// The default threshold of 0.7 means: if vendor metrics are >70% correlated,
// the degradation is likely external, not vendor-specific.
func NewCrossVendorCorrelation(threshold float64) *CrossVendorCorrelation {
	return &CrossVendorCorrelation{Threshold: threshold}
}

// VendorStream holds a named metric stream for one vendor.
type VendorStream struct {
	Vendor  string
	Metrics []float64
}

// CorrelationResult captures the cross-vendor correlation analysis.
type CorrelationResult struct {
	Score          float64 // Pearson r, -1 to 1
	IsCorrelated   bool    // above threshold
	Pairs          []PairCorrelation
	Recommendation string
}

// PairCorrelation is the correlation between two vendors.
type PairCorrelation struct {
	VendorA string
	VendorB string
	R       float64
}

// Analyze computes cross-vendor correlation between all vendor pairs.
// Returns the maximum pairwise correlation — if any pair is highly correlated,
// the degradation is likely external.
func (cvc *CrossVendorCorrelation) Analyze(streams []VendorStream) CorrelationResult {
	result := CorrelationResult{
		Score: 0, // 0 = no correlation
	}

	n := len(streams)
	if n < 2 {
		result.Recommendation = "insufficient vendors for correlation analysis"
		return result
	}

	maxR := 0.0
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			r := pearson(streams[i].Metrics, streams[j].Metrics)
			pair := PairCorrelation{
				VendorA: streams[i].Vendor,
				VendorB: streams[j].Vendor,
				R:       r,
			}
			result.Pairs = append(result.Pairs, pair)

			absR := math.Abs(r)
			if absR > maxR {
				maxR = absR
			}
		}
	}

	result.Score = maxR
	result.IsCorrelated = maxR >= cvc.Threshold

	if result.IsCorrelated {
		result.Recommendation = "high cross-vendor correlation detected — likely external cause (network/cloud), escalate to Warden"
	} else {
		result.Recommendation = "vendor metrics are independent — degradation is vendor-specific"
	}

	return result
}

// pearson computes Pearson correlation coefficient between two equal-length vectors.
// Returns 0 if vectors differ in length or have zero variance.
func pearson(x, y []float64) float64 {
	if len(x) != len(y) || len(x) == 0 {
		return 0
	}

	n := float64(len(x))
	var sumX, sumY, sumXY, sumX2, sumY2 float64
	for i := range x {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumX2 += x[i] * x[i]
		sumY2 += y[i] * y[i]
	}

	num := n*sumXY - sumX*sumY
	denX := n*sumX2 - sumX*sumX
	denY := n*sumY2 - sumY*sumY

	if denX <= 0 || denY <= 0 {
		return 0
	}

	return num / math.Sqrt(denX*denY)
}
