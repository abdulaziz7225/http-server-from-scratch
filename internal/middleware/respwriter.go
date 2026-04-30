// Package middleware contains request-scoped HTTP middleware: logging, metrics, tracing.
package middleware

import "net/http"

// responseWriter wraps http.ResponseWriter to capture the status code and bytes
// written, so the surrounding middleware can record them after the handler returns.
type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *responseWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func (w *responseWriter) Status() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func (w *responseWriter) Bytes() int { return w.bytes }
