package workspace

import "testing"

func TestLabelCorrelatedIsSessionAssociated(t *testing.T) {
	if got := Label(true); got != AttributionSessionAssociated {
		t.Fatalf("Label(true) = %q, want %q", got, AttributionSessionAssociated)
	}
}

func TestLabelUncorrelatedIsUnattributed(t *testing.T) {
	if got := Label(false); got != AttributionUnattributed {
		t.Fatalf("Label(false) = %q, want %q", got, AttributionUnattributed)
	}
}

func TestLabelNeverReturnsAnyOtherValue(t *testing.T) {
	for _, correlated := range []bool{true, false} {
		got := Label(correlated)
		if got != AttributionSessionAssociated && got != AttributionUnattributed {
			t.Fatalf("Label(%v) = %q, want one of the two defined Attribution values", correlated, got)
		}
	}
}
