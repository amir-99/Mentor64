// Package observe records bounded operational spans. It never exports attributes,
// query strings, job arguments, prompts, arbitrary errors or learner identities.
package observe

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type sink struct{}

func (sink) Shutdown(context.Context) error { return nil }
func (sink) ExportSpans(_ context.Context, spans []sdk.ReadOnlySpan) error {
	for _, s := range spans {
		if s.InstrumentationScope().Name != "mentor64" {
			continue
		}
		name := s.Name()
		switch name {
		case "request", "engine", "worker", "provider":
		default:
			continue
		}
		slog.Info("operation", "trace", s.SpanContext().TraceID().String(), "operation", name, "duration_ms", s.EndTime().Sub(s.StartTime()).Milliseconds(), "status", s.Status().Code.String())
	}
	return nil
}

func Install() func() {
	p := sdk.NewTracerProvider(sdk.WithSyncer(sink{}))
	otel.SetTracerProvider(p)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = p.Shutdown(ctx)
	}
}
func Begin(ctx context.Context, name string) (context.Context, trace.Span) {
	return otel.Tracer("mentor64").Start(ctx, name)
}
func Finish(span trace.Span, failed bool) {
	status := codes.Ok
	if failed {
		status = codes.Error
	}
	span.SetStatus(status, "")
	span.End()
}
