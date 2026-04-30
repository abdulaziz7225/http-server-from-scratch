package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"http_from_scratch/internal/middleware"
	"http_from_scratch/internal/observability"
	"http_from_scratch/internal/users"
)

const (
	addr        = ":8443"
	metricsAddr = ":9090"
)

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func metricsMux() *http.ServeMux {
	m := http.NewServeMux()
	m.Handle("/metrics", promhttp.Handler())
	return m
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownTracer, err := observability.InitTracer(ctx, "httpserver")
	if err != nil {
		slog.Error("init tracer", "err", err)
		os.Exit(1)
	}

	cert, err := selfSignedCert()
	if err != nil {
		slog.Error("generate self-signed certificate", "err", err)
		os.Exit(1)
	}

	listener, err := tls.Listen("tcp", addr, &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})
	if err != nil {
		slog.Error("listen for TLS connections", "err", err)
		os.Exit(1)
	}

	userHandler := users.NewHandler(users.NewStore())

	mux := http.NewServeMux()
	mux.HandleFunc("/health", health)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("GET /users", userHandler.List)
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("PUT /users/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /users/{id}", userHandler.Delete)

	var handler http.Handler = mux
	handler = middleware.Metrics(handler)
	handler = middleware.Logging(handler)
	handler = middleware.Tracing(handler)

	metricsServer := &http.Server{Addr: metricsAddr, Handler: metricsMux()}

	slog.Info("listening for HTTPS connections", "addr", addr)
	serve(ctx, listener, metricsServer, handler)

	flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := shutdownTracer(flushCtx); err != nil {
		slog.Error("shutdown tracer", "err", err)
	}
	slog.Info("shutdown complete")
}
