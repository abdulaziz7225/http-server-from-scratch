package main

import (
	"log/slog"
	"net"
	"os"
)

const addr = ":8080"

func main() {

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("Failed to listen for new tcp connections", "err", err)
		os.Exit(1)
	}
	defer listener.Close()

	for {
		panic("implement me")
		/*
			Functions that might be useful:
				conn, err := listener.Accept()
				mux := http.NewServeMux()
				http1.HandleConnection(conn, mux)

		*/
	}
}
