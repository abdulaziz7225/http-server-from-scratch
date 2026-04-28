package http1

import (
	"bufio"
	"log/slog"
	"net"
	"net/http"

	"http_from_scratch/internal/http1/parser"
)

func HandleConnection(conn net.Conn, mux *http.ServeMux) {
	defer conn.Close()

	r, err := parser.ParseRequest(bufio.NewReader(conn))
	if err != nil {
		slog.Error(err.Error())
		return
	}
	w := NewResponse(conn)

	mux.ServeHTTP(w, r)
}

/*
func GetUser(r *http.Request, w *http.ResponseWriter)  {
	w.Write([]byte("lul"))
	answer := "HTTP/1.1 " + w.Header().Get("Status-Code") + " OK\r\n\r\n"
	conn.Write([]byte(answer))
}

func PostUser(request *http.Request, w *http.ResponseWriter) {
	w.Write([]byte("lul"))
	answer := "HTTP/1.1 " + w.Header().Get("Status-Code") + " OK\r\n\r\n"
	conn.Write([]byte(answer))
}*/
