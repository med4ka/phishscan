package eval

import (
	"math"
	"testing"
)

// TestWilsonInterval checks bounds against values worked out by hand from the closed form.
func TestWilsonInterval(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		k, n           int
		wantLo, wantHi float64
		wantEstimate   float64
	}{
		{name: "sampel kosong", k: 0, n: 0, wantLo: 0, wantHi: 0, wantEstimate: 0},
		{name: "nol dari sepuluh", k: 0, n: 10, wantLo: 0, wantHi: 0.2775, wantEstimate: 0},
		{name: "sepuluh dari sepuluh", k: 10, n: 10, wantLo: 0.7225, wantHi: 1, wantEstimate: 1},
		{name: "lima dari sepuluh", k: 5, n: 10, wantLo: 0.2366, wantHi: 0.7634, wantEstimate: 0.5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := wilsonInterval(tc.k, tc.n)
			if math.Abs(got.Low-tc.wantLo) > 1e-9 || math.Abs(got.High-tc.wantHi) > 1e-9 {
				t.Errorf("wilsonInterval(%d, %d) = [%v, %v], ingin [%v, %v]", tc.k, tc.n, got.Low, got.High, tc.wantLo, tc.wantHi)
			}
			if math.Abs(got.Estimate-tc.wantEstimate) > 1e-9 {
				t.Errorf("Estimate = %v, ingin %v", got.Estimate, tc.wantEstimate)
			}
		})
	}
}

// TestMetricFillIntervals checks the interval sample sizes come from the right denominators.
func TestMetricFillIntervals(t *testing.T) {
	t.Parallel()

	m := Metric{Confusion: Confusion{TP: 2, FP: 0, TN: 5, FN: 3}}
	m.fill()

	if m.CI.Precision.Estimate != 1 || m.CI.Precision.High != 1 {
		t.Errorf("precision interval = %+v, ingin batas atas 1", m.CI.Precision)
	}
	if math.Abs(m.CI.Recall.Low-0.1176) > 1e-4 || math.Abs(m.CI.Recall.High-0.7693) > 1e-4 {
		t.Errorf("recall interval = %+v, ingin sekitar [0.1176, 0.7693]", m.CI.Recall)
	}
	if m.CI.FPR.Estimate != 0 || m.CI.FPR.Low != 0 {
		t.Errorf("fpr interval = %+v, ingin mulai dari 0", m.CI.FPR)
	}
}
