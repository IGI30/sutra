package tracing

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// A caller's "sampled" flag must not force the server to record: with ratio 0 a
// remote sampled parent is dropped; with ratio 1 a remote unsampled parent is kept.
func TestSamplerIgnoresRemoteSampledFlag(t *testing.T) {
	tid, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	sid, _ := trace.SpanIDFromHex("00f067aa0ba902b7")
	for _, c := range []struct {
		ratio   float64
		flags   trace.TraceFlags
		sampled bool
	}{{0, trace.FlagsSampled, false}, {1, 0, true}} {
		rec := tracetest.NewSpanRecorder()
		tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(Sampler(c.ratio)), sdktrace.WithSpanProcessor(rec))
		parent := trace.ContextWithRemoteSpanContext(context.Background(),
			trace.NewSpanContext(trace.SpanContextConfig{TraceID: tid, SpanID: sid, TraceFlags: c.flags, Remote: true}))
		_, span := tp.Tracer("t").Start(parent, "x")
		if span.SpanContext().IsSampled() != c.sampled {
			t.Fatalf("ratio %v, remote flags %v: sampled=%v", c.ratio, c.flags, span.SpanContext().IsSampled())
		}
		span.End()
	}
}

func TestSetErrorTruncates(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	_, span := tp.Tracer("t").Start(context.Background(), "x")
	SetError(span, errors.New(strings.Repeat("stack ", 1000)))
	span.End()
	s := rec.Ended()[0]
	if len(s.Status().Description) > 260 {
		t.Fatalf("status %d bytes", len(s.Status().Description))
	}
}

// A value the server cannot use keeps every trace, and one warning says so.
func TestSampleRatio(t *testing.T) {
	for _, c := range []struct {
		arg   string
		ratio float64
		warns bool
	}{
		{"", 1, false}, {"0", 0, false}, {"0.05", 0.05, false}, {"1", 1, false},
		{"5", 1, true}, {"-1", 1, true}, {"5%", 1, true}, {"NaN", 1, true},
	} {
		t.Run(c.arg, func(t *testing.T) {
			t.Setenv("OTEL_TRACES_SAMPLER_ARG", c.arg)
			if c.arg == "" {
				os.Unsetenv("OTEL_TRACES_SAMPLER_ARG") // t.Setenv restores it afterwards
			}
			var out bytes.Buffer
			if got := SampleRatio(slog.New(slog.NewTextHandler(&out, nil))); got != c.ratio {
				t.Errorf("ratio %v, want %v", got, c.ratio)
			}
			warnings := strings.Count(out.String(), "level=WARN")
			if c.warns && (warnings != 1 || !strings.Contains(out.String(), "OTEL_TRACES_SAMPLER_ARG") || !strings.Contains(out.String(), "value="+c.arg)) {
				t.Errorf("want one warning with the variable and %q, got %q", c.arg, out.String())
			}
			if !c.warns && out.Len() != 0 {
				t.Errorf("unexpected log: %q", out.String())
			}
		})
	}
}
