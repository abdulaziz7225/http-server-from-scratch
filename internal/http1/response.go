package http1

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

var _ http.ResponseWriter = &Response{}

type Response struct {
	conn        net.Conn
	header      http.Header
	statusCode  int
	headersSent bool
}

func NewResponse(conn net.Conn) *Response {
	return &Response{
		conn:       conn,
		header:     http.Header{},
		statusCode: http.StatusOK,
	}
}

func (r *Response) Header() http.Header {
	return r.header
}

func (r *Response) WriteHeader(statusCode int) {
	if r.headersSent {
		return
	}
	r.statusCode = statusCode
	r.flushHeaders()
}

func (r *Response) Write(data []byte) (int, error) {
	if !r.headersSent {
		r.flushHeaders()
	}
	return r.conn.Write(data)
}

func (r *Response) flushHeaders() {
	statusLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", r.statusCode, http.StatusText(r.statusCode))
	r.conn.Write([]byte(statusLine))

	for key, values := range r.header {
		headerLine := fmt.Sprintf("%s: %s\r\n", key, strings.Join(values, ","))
		r.conn.Write([]byte(headerLine))
	}

	r.conn.Write([]byte("\r\n"))
	r.headersSent = true
}
