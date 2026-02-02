package cache

import (
	"bytes"
	"net/http"
)

// ResponseRecorder captures the HTTP response status, header and body.
type ResponseRecorder struct {
	http.ResponseWriter
	StatusCode  int
	Body        bytes.Buffer
	WroteHeader bool
}

func (r *ResponseRecorder) WriteHeader(statusCode int) {
	if r.WroteHeader {
		return
	}
	r.StatusCode = statusCode
	r.WroteHeader = true
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *ResponseRecorder) Write(b []byte) (int, error) {
	if !r.WroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	r.Body.Write(b)
	return r.ResponseWriter.Write(b)
}
