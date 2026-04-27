package http1

import "net/http"

var _ http.ResponseWriter = &Response{}

type Response struct {
}

func NewResponse() *Response {
	panic("implement me")
}

func (r *Response) Header() http.Header {
	panic("implement me")
}

func (r *Response) Write(data []byte) (int, error) {
	panic("implement me")
}

func (r *Response) WriteHeader(statusCode int) {
	panic("implement me")
}
