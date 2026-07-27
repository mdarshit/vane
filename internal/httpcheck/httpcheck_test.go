package httpcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckMeasuresHTTPResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	result, err := New().Check(context.Background(), srv.URL, "GET", 5*time.Second, true)
	if err != nil {
		t.Fatal(err)
	}
	if result.StatusCode != http.StatusCreated || result.Bytes != 2 || result.Method != "GET" || result.TotalMS <= 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestNormalizeURLAddsHTTPS(t *testing.T) {
	got, err := normalizeURL("example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://example.com" {
		t.Fatalf("url=%q", got)
	}
}

func TestCheckRejectsUnsupportedMethod(t *testing.T) {
	_, err := New().Check(context.Background(), "https://example.com", "POST", time.Second, true)
	if err == nil {
		t.Fatal("expected error")
	}
}
