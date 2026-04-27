package http1

import (
	"net/http"
	"strconv"
)

var _ http.ResponseWriter = &Response{}

type Response struct {
	header http.Header //TODO: Replace with own struct?
	body   []byte
}

func NewResponse() *Response {
	return &Response{http.Header{}, []byte{}}
}

func (r *Response) Header() http.Header {
	return r.header
}

func (r *Response) Write(data []byte) (int, error) {
	r.WriteHeader(http.StatusOK)
	r.body = append(r.body, data...)
	// TODO: Send the response.
	return len(r.body), nil
}

func (r *Response) WriteHeader(statusCode int) {
	r.header.Set("Status-Code", strconv.Itoa(statusCode))
}
