package http1

import (
	"net"
	"net/http"
)

func HandleConnection(conn net.Conn, mux *http.ServeMux) {
	panic("implement me")

	//r, err := ParseRequest(...)
	//w := NewResponse()
	//mux.ServeHTTP(r, w)
}
