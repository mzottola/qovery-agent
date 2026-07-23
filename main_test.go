package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloDemoHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/demo", nil)
	rec := httptest.NewRecorder()

	helloDemoHandler(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	if got, want := string(body), "Hello demo"; got != want {
		t.Errorf("unexpected body: got %q, want %q", got, want)
	}
}
