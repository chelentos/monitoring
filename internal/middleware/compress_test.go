package middleware

import (
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestWithCompressFinalizesResponseAfterPanic(t *testing.T) {
	const body = `{"status":"ok"}`
	const handlerPanic = "test handler panic"
	handler := WithCompress(zap.NewNop())(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := io.WriteString(w, body); err != nil {
			t.Fatal(err)
		}
		panic(handlerPanic)
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	response := httptest.NewRecorder()
	func() {
		defer func() {
			if got := recover(); got != handlerPanic {
				t.Fatalf("expected handler panic to propagate, got %v", got)
			}
		}()
		handler.ServeHTTP(response, request)
	}()

	if encoding := response.Result().Header.Get("Content-Encoding"); encoding != "gzip" {
		t.Fatalf("Content-Encoding = %q; want gzip", encoding)
	}
	reader, err := gzip.NewReader(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != body {
		t.Fatalf("decompressed response = %q; want %q", got, body)
	}
}

func TestWithCompressLogsCloseError(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	handler := WithCompress(zap.New(core))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	writeErr := errors.New("response write failed")
	handler.ServeHTTP(&failingResponseWriter{ResponseWriter: httptest.NewRecorder(), err: writeErr}, request)

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("got %d error logs, want 1", len(entries))
	}
	entry := entries[0]
	if entry.Message != "failed to close gzip response writer" || entry.ContextMap()["error"] != writeErr.Error() {
		t.Fatalf("unexpected error log: %+v", entry)
	}
}

type failingResponseWriter struct {
	http.ResponseWriter
	err error
}

func (w *failingResponseWriter) Write([]byte) (int, error) {
	return 0, w.err
}
