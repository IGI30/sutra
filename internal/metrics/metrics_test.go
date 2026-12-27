package metrics

import (
	"testing"

	dto "github.com/prometheus/client_model/go"
)

func TestArchiverEnabled(t *testing.T) {
	t.Cleanup(func() { SetArchiverEnabled(false) })
	for _, tc := range []struct {
		enabled bool
		want    float64
	}{{true, 1}, {false, 0}} {
		SetArchiverEnabled(tc.enabled)
		var m dto.Metric
		if err := archiverEnabled.Write(&m); err != nil {
			t.Fatal(err)
		}
		if m.GetGauge() == nil || m.GetGauge().GetValue() != tc.want {
			t.Fatalf("enabled=%v: got %v, want gauge %v", tc.enabled, m.String(), tc.want)
		}
	}
}
