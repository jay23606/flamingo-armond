package telemetry

import (
	"bytes"
	"log/slog"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestSampler_ParsesRatio(t *testing.T) {
	for _, tc := range []struct {
		arg      string
		ratio    float64
		warnings int
	}{
		{"", 1, 0},
		{"0.5", 0.5, 0},
		{"0", 0, 0},
		{"1", 1, 0},
		{"not-a-float", 1, 1},
		{"2.0", 1, 1},
		{"-0.1", 1, 1},
	} {
		t.Run("arg="+tc.arg, func(t *testing.T) {
			t.Setenv("OTEL_TRACES_SAMPLER_ARG", tc.arg)
			var buf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buf, nil))
			got := sampler(logger).Description()
			want := sdktrace.ParentBased(sdktrace.TraceIDRatioBased(tc.ratio)).Description()
			if got != want {
				t.Errorf("Description() = %q, want %q", got, want)
			}
			if n := bytes.Count(buf.Bytes(), []byte(`"level":"WARN"`)); n != tc.warnings {
				t.Errorf("warnings = %d, want %d: %s", n, tc.warnings, buf.String())
			}
		})
	}
}
