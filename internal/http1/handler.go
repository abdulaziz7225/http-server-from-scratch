package http1

import (
	"bufio"
	"log/slog"
	"net"
	"net/http"

	"http_from_scratch/internal/http1/parser"
)

func HandleConnection(conn net.Conn, h http.Handler) {
	defer conn.Close()

	r, err := parser.ParseRequest(bufio.NewReader(conn))
	if err != nil {
		slog.Error(err.Error())
		return
	}
	r.RemoteAddr = conn.RemoteAddr().String()
	w := NewResponse(conn)

	h.ServeHTTP(w, r)
}
