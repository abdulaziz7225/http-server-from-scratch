package main

import (
	"http_from_scratch/internal/http1"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
)

const addr = ":8080"

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile | log.Ltime)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("Failed to listen for new tcp connections", "err", err)
		os.Exit(1)
	}
	defer listener.Close()

	mux := http.NewServeMux()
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
