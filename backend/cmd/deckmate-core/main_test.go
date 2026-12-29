package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	var body struct{ Status string }
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &body) != nil || body.Status != "ok" {
		t.Fatalf("unexpected health response: %d %s", response.Code, response.Body)
	}
}

func TestVersion(t *testing.T) {
	response := httptest.NewRecorder()
	handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/version", nil))
	var body versionResponse
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &body) != nil {
		t.Fatalf("unexpected version response: %d %s", response.Code, response.Body)
	}
	if body.Service != service || body.Version != version {
		t.Fatalf("unexpected version: %+v", body)
	}
}
