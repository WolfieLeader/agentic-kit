package evals

import (
	"math"
	"testing"
)

// TestVerdictBar pins the bar for a keep: the p-values Fisher's exact test
// gives by hand, and where each split lands.
func TestVerdictBar(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		control       bool
		with, without int
		trials        int
		p             float64
		want          string
	}{
		{false, 1, 0, 3, 0.5, verdictInconclusive},
		{false, 3, 0, 3, 1.0 / 20, verdictKeep},
		{false, 3, 0, 5, 10.0 / 120, verdictInconclusive},
		{false, 4, 0, 5, 5.0 / 210, verdictKeep},
		{false, 4, 1, 5, 26.0 / 252, verdictInconclusive},
		{false, 5, 1, 5, 5.0 / 210, verdictKeep},
		{false, 2, 2, 5, 0.738095238095, verdictRetire},
		{false, 0, 0, 5, 1, verdictNoSignal},
		{false, 1, 3, 5, 0.976190476190, verdictRetire},
		{true, 1, 0, 1, 0.5, verdictControlFailed},
		{true, 5, 0, 5, 1.0 / 252, verdictControlPassed},
	} {
		with, without := Arm{Passes: tt.with}, Arm{Passes: tt.without}

		if p := fisher(tt.with, tt.without, tt.trials); math.Abs(p-tt.p) > 1e-9 {
			t.Errorf("%d/%d vs %d/%d: p %g, want %g", tt.with, tt.trials, tt.without, tt.trials, p, tt.p)
		}

		if got := verdict(tt.control, with, without, tt.trials); got != tt.want {
			t.Errorf("%d/%d vs %d/%d (control %t): %s, want %s", tt.with, tt.trials, tt.without, tt.trials, tt.control, got, tt.want)
		}
	}

	// A keep also needs no more false positives than the arm without.
	if got := verdict(false, Arm{Passes: 5, FalsePositives: 2}, Arm{Passes: 0, FalsePositives: 1}, 5); got != verdictInconclusive {
		t.Errorf("a keep with more false positives: %s", got)
	}
}
