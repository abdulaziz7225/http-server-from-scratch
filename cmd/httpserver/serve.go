package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"http_from_scratch/internal/http1"
)

const shutdownTimeout = 10 * time.Second

// serve runs the accept loop on listener and the metrics sidecar in parallel.
// When ctx is cancelled, the listener is closed, in-flight connections are
// drained (up to shutdownTimeout), then the metrics server is stopped.
func serve(ctx context.Context, listener net.Listener, metricsServer *http.Server, handler http.Handler) {
	go func() {
		slog.Info("metrics listener", "addr", metricsServer.Addr)
		if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("metrics listener", "err", err)
		}
	}()

	go func() {
		<-ctx.Done()
		slog.Info("shutdown signal received, closing listener")
		_ = listener.Close()
	}()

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
}
