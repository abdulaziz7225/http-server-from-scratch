// Package observability sets up the OpenTelemetry tracer provider.
//
// For now the exporter is stdout — traces print to the server's own log stream,
// which is fine for local dev without a collector. To switch to OTLP later,
// replace stdouttrace.New(...) with the OTLP gRPC exporter and point it at
// the collector endpoint (typically env var OTEL_EXPORTER_OTLP_ENDPOINT).
package observability

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/attribute"
)

// InitTracer registers a global TracerProvider that exports spans to stdout
// in pretty-printed JSON. The returned shutdown func should be called on exit
// to flush any in-flight batches.
func InitTracer(ctx context.Context, serviceName string) (func(context.Context) error, error) {
	exp, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, fmt.Errorf("create stdout exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			attribute.String("service.name", serviceName),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil
}
