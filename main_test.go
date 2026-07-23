package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloQoveryHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/hello-qovery", nil)
	rec := httptest.NewRecorder()

	helloQoveryHandler(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	if got, want := string(body), "Hello Qovery"; got != want {
		t.Errorf("unexpected body: got %q, want %q", got, want)
	}
}
