package eval

import "math"

// z95 is the two-sided 95% normal quantile used by the Wilson interval.
const z95 = 1.96

// Interval is a proportion estimate together with its Wilson score bounds.
type Interval struct {
	Estimate float64 `json:"estimate"`
	Low      float64 `json:"low"`
	High     float64 `json:"high"`
}

// Intervals groups the three reported Wilson intervals of one metric.
type Intervals struct {
	Precision Interval `json:"precision"`
	Recall    Interval `json:"recall"`
	FPR       Interval `json:"fpr"`
}

// wilsonInterval returns the Wilson score interval for k successes out of n trials.
func wilsonInterval(k, n int) Interval {
	if n <= 0 {
		return Interval{}
	}
	p := float64(k) / float64(n)
	denom := 1 + z95*z95/float64(n)
	center := (p + z95*z95/(2*float64(n))) / denom
	half := z95 * math.Sqrt(p*(1-p)/float64(n)+z95*z95/(4*float64(n)*float64(n))) / denom
	return Interval{
		Estimate: round(p),
		Low:      round(math.Max(0, center-half)),
		High:     round(math.Min(1, center+half)),
	}
}
