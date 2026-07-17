package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFoobarHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/foobar", nil)
	rr := httptest.NewRecorder()

	foobarHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var body map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got := body["foo"]; got != "bar" {
		t.Errorf("expected foo=bar, got foo=%q", got)
	}
}
