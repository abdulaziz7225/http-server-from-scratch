package http1

import (
	"bufio"
	"log/slog"
	"net"
	"net/http"
)

func HandleConnection(conn net.Conn, mux *http.ServeMux) {
	defer conn.Close()
	r, err := ParseRequest(bufio.NewReader(conn))
	if err != nil {
		slog.Error(err.Error())
	}
	w := NewResponse()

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
