package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResponseWriterFlushSendsStatusOnce(t *testing.T) {
	recorder := httptest.NewRecorder()
	writer := &responseWriter{ResponseWriter: recorder, statusCode: http.StatusOK}
	if err := http.NewResponseController(writer).Flush(); err != nil {
		t.Fatalf("Flush() error = %v", err)
	}
	if !writer.written {
		t.Fatal("Flush() did not record the status")
	}
	if _, err := writer.Write([]byte("data: x\n\n")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if !recorder.Flushed || recorder.Code != http.StatusOK {
		t.Fatalf("recorder flushed=%v code=%d", recorder.Flushed, recorder.Code)
	}
}
