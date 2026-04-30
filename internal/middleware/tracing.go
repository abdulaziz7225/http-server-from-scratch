package middleware

import (
	"net/http"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "http_from_scratch/server"

// Tracing wraps each request in a server span. Span name starts as the bare
// HTTP method and gets refined to "{method} {route}" once the mux matches,
// matching the OpenTelemetry HTTP semantic convention so traces aggregate by
// route instead of raw URL.
func Tracing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracer := otel.Tracer(tracerName)
		ctx, span := tracer.Start(r.Context(), r.Method,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("http.method", r.Method),
				attribute.String("http.target", r.URL.Path),
				attribute.String("http.scheme", "https"),
			),
		)
		defer span.End()

		rw := &responseWriter{ResponseWriter: w}
		ctxReq := r.WithContext(ctx)
		next.ServeHTTP(rw, ctxReq)

		// ServeMux sets Pattern on the request when it matches a route.
		// Pattern looks like "POST /users/{id}" or "/health" (no method when the
		// pattern was registered without one). Strip the leading method so the
		// http.route attribute is just the path template.
		if ctxReq.Pattern != "" {
			route := ctxReq.Pattern
			if i := strings.Index(route, " "); i >= 0 {
				route = route[i+1:]
			}
			span.SetName(r.Method + " " + route)
			span.SetAttributes(attribute.String("http.route", route))
		}
		span.SetAttributes(attribute.Int("http.status_code", rw.Status()))
	})
}
