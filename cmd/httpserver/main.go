package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"http_from_scratch/internal/http1"
	"http_from_scratch/internal/middleware"
	"http_from_scratch/internal/observability"
	"http_from_scratch/internal/users"
)

const (
	addr            = ":8443"
	metricsAddr     = ":9090"
	shutdownTimeout = 10 * time.Second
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

	// On signal, close the listener so Accept returns net.ErrClosed and the loop exits.
	go func() {
		<-ctx.Done()
		slog.Info("shutdown signal received, closing listener")
		_ = listener.Close()
	}()

	// Plaintext metrics listener for Prometheus to scrape, separate from the
	// TLS port so scrape jobs don't need to skip cert verification.
	metricsServer := &http.Server{
		Addr:    metricsAddr,
		Handler: metricsMux(),
	}
	go func() {
		slog.Info("metrics listener", "addr", metricsAddr)
		if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("metrics listener", "err", err)
		}
	}()

	slog.Info("listening for HTTPS connections", "addr", addr)

	var inFlight sync.WaitGroup
	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			slog.Error("accept connection", "err", err)
			continue
		}
		inFlight.Add(1)
		go func() {
			defer inFlight.Done()
			http1.HandleConnection(conn, handler)
		}()
	}

	// Drain in-flight requests with a timeout, then flush the tracer.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := metricsServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown metrics listener", "err", err)
	}

	done := make(chan struct{})
	go func() {
		inFlight.Wait()
		close(done)
	}()
	select {
	case <-done:
		slog.Info("in-flight requests drained")
	case <-shutdownCtx.Done():
		slog.Warn("shutdown timeout reached, abandoning in-flight requests")
	}

	if err := shutdownTracer(shutdownCtx); err != nil {
		slog.Error("shutdown tracer", "err", err)
	}
	slog.Info("shutdown complete")
}
