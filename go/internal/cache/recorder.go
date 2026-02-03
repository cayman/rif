package cache

import (
	"bytes"
	"log"
	"net/http"
)

// ResponseRecorder combines response recording and helper methods.
type ResponseRecorder struct {
	http.ResponseWriter
	StatusCode  int
	Body        bytes.Buffer
	WroteHeader bool
}

// NewResponseRecorder creates a new ResponseRecorder
func NewResponseRecorder(w http.ResponseWriter) *ResponseRecorder {
	return &ResponseRecorder{
		ResponseWriter: w,
		StatusCode:     http.StatusOK, // Default status
	}
}

// WriteHeader captures the status code and writes it to the underlying writer.
func (w *ResponseRecorder) WriteHeader(statusCode int) {
	if w.WroteHeader {
		return
	}
	w.StatusCode = statusCode
	w.WroteHeader = true
	w.ResponseWriter.WriteHeader(statusCode)
}

// Write captures the body and writes it to the underlying writer.
func (w *ResponseRecorder) Write(b []byte) (int, error) {
	if !w.WroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	w.Body.Write(b) // Capture for cache
	return w.ResponseWriter.Write(b)
}

// WriteResponse writes the cached headers and body to the response.
func (w *ResponseRecorder) WriteResponse(header http.Header, body []byte) {
	// Copy headers
	for key, values := range header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Write status and body
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(body); err != nil {
		log.Printf("Failed to write cached response: %v", err)
	}
}
