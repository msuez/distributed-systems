package telemetrytest

import (
	"context"
	"fmt"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

// Recording holds the spans and metrics of one test in memory.
type Recording struct {
	*tracetest.SpanRecorder
	reader *sdkmetric.ManualReader
}

// Record sends the global providers to memory until the test ends. Tests that use it must not run
// in parallel.
func Record(t testing.TB) *Recording {
	t.Helper()
	r := &Recording{SpanRecorder: tracetest.NewSpanRecorder(), reader: sdkmetric.NewManualReader()}
	// What earlier tests registered globally is handed to the first provider set, so that one is
	// thrown away.
	otel.SetMeterProvider(metricnoop.NewMeterProvider())
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(r.SpanRecorder)))
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(r.reader)))
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(tracenoop.NewTracerProvider())
		otel.SetMeterProvider(metricnoop.NewMeterProvider())
	})
	return r
}

// Span returns the first ended span with this name, failing the test when there is none.
func (r *Recording) Span(t testing.TB, name string) sdktrace.ReadOnlySpan {
	t.Helper()
	var names []string
	for _, span := range r.Ended() {
		if span.Name() == name {
			return span
		}
		names = append(names, span.Name())
	}
	t.Fatalf("no span %q among %q", name, names)
	return nil
}

// Attributes returns the attributes of span as "key" to printed value.
func Attributes(span sdktrace.ReadOnlySpan) map[string]string {
	out := map[string]string{}
	for _, kv := range span.Attributes() {
		out[string(kv.Key)] = kv.Value.String()
	}
	return out
}

// Points returns the values of a metric by its attributes, written "a=1,b=2". The value of a
// histogram is how many times it was recorded.
func (r *Recording) Points(t testing.TB, name string) map[string]float64 {
	t.Helper()
	var all metricdata.ResourceMetrics
	if err := r.reader.Collect(context.Background(), &all); err != nil {
		t.Fatal(err)
	}
	out := map[string]float64{}
	put := func(set attribute.Set, value float64) { out[set.Encoded(attribute.DefaultEncoder())] = value }
	for _, scope := range all.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name != name {
				continue
			}
			switch data := m.Data.(type) {
			case metricdata.Sum[int64]:
				for _, p := range data.DataPoints {
					put(p.Attributes, float64(p.Value))
				}
			case metricdata.Gauge[int64]:
				for _, p := range data.DataPoints {
					put(p.Attributes, float64(p.Value))
				}
			case metricdata.Gauge[float64]:
				for _, p := range data.DataPoints {
					put(p.Attributes, p.Value)
				}
			case metricdata.Histogram[float64]:
				for _, p := range data.DataPoints {
					put(p.Attributes, float64(p.Count))
				}
			default:
				t.Fatalf("%s has an unexpected kind %T", name, data)
			}
		}
	}
	return out
}

// Dump returns everything recorded as text, to search it for what must not be there.
func (r *Recording) Dump(t testing.TB) string {
	t.Helper()
	var all metricdata.ResourceMetrics
	if err := r.reader.Collect(context.Background(), &all); err != nil {
		t.Fatal(err)
	}
	out := fmt.Sprintf("%+v", all.ScopeMetrics)
	for _, span := range r.Ended() {
		out += fmt.Sprintf("\n%s %v %v %v", span.Name(), Attributes(span), span.Status(), span.Events())
	}
	return out
}
