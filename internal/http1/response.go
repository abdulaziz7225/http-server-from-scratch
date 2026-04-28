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
	if !r.headersSent {
		r.statusCode = statusCode
	}
}

func (r *Response) Write(data []byte) (int, error) {
	if !r.headersSent {
		statusText := http.StatusText(r.statusCode)
		statusLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", r.statusCode, statusText)
		r.conn.Write([]byte(statusLine))

		for key, values := range r.header {
			headerLine := fmt.Sprintf("%s: %s\r\n", key, strings.Join(values, ","))
			r.conn.Write([]byte(headerLine))
		}

		r.conn.Write([]byte("\r\n"))
		r.headersSent = true
	}

	return r.conn.Write(data)
}
