package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithCompressFinalizesResponseAfterPanic(t *testing.T) {
	const body = `{"status":"ok"}`
	const handlerPanic = "test handler panic"
	handler := WithCompress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
