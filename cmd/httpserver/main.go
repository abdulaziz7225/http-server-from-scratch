package main

import (
	"crypto/tls"
	"encoding/json"
	"http_from_scratch/internal/http1"
	"http_from_scratch/internal/users"
	"log"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"time"
)

const addr = ":8443"

var startTime = time.Now()

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func metrics(w http.ResponseWriter, r *http.Request) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"uptime_seconds": int64(time.Since(startTime).Seconds()),
		"goroutines":     runtime.NumGoroutine(),
		"alloc_bytes":    mem.Alloc,
	})
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile | log.Ltime)

	cert, err := selfSignedCert()
	if err != nil {
		slog.Error("Failed to generate self-signed certificate", "err", err)
		os.Exit(1)
	}

	listener, err := tls.Listen("tcp", addr, &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})
	if err != nil {
		slog.Error("Failed to listen for new TLS connections", "err", err)
		os.Exit(1)
	}
	defer listener.Close()

	slog.Info("Listening for HTTPS connections", "addr", addr)

	userHandler := users.NewHandler(users.NewStore())

	mux := http.NewServeMux()
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/metrics", metrics)
	mux.HandleFunc("GET /users", userHandler.List)
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("PUT /users/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /users/{id}", userHandler.Delete)

	for {
		conn, err := listener.Accept()
		if err != nil {
			slog.Error("Failed to accept new connection", "err", err)
			continue
		}
		slog.Info("Accepted new connection")
		go http1.HandleConnection(conn, mux)
	}
}
