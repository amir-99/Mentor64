package observe

import (
	"bytes"
	"context"
	"errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"log/slog"
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	old := slog.Default()
	defer slog.SetDefault(old)
	var out bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&out, nil)))
	p := otel.GetTracerProvider()
	defer otel.SetTracerProvider(p)
	stop := Install()
	ctx, span := Begin(context.Background(), "worker")
	_, engine := Begin(ctx, "engine")
	if !engine.SpanContext().TraceID().IsValid() || engine.SpanContext().TraceID() != span.SpanContext().TraceID() {
		t.Fatal("correlation")
	}
	engine.RecordError(errors.New("private-marker"))
	span.SetAttributes(attribute.String("password", "private-marker"))
	Finish(engine, true)
	Finish(span, false)
	_, bad := Begin(ctx, "private-marker")
	Finish(bad, false)
	stop()
	if strings.Contains(out.String(), "private-marker") || strings.Count(out.String(), `"operation":`) != 2 || !strings.Contains(out.String(), `"status":"Error"`) {
		t.Fatal("invalid diagnostic fields")
	}
}
