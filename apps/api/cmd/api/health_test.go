package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

type responseBody struct {
	Data struct {
		Status  string `json:"status"`
		Env     string `json:"env"`
		Version string `json:"version"`
	} `json:"data"`
}

func TestHealth(t *testing.T) {
	app := &application{
		config: config{
			addr:    ":8080",
			env:     "test",
			version: "0.0.1",
		},
		logger: zap.NewNop().Sugar(),
	}

	req := httptest.NewRequest("GET", "/v1/health", nil)
	rr := httptest.NewRecorder()

	handler := app.mount()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code 200, got %d", rr.Code)
	}

	t.Logf("response body: %s", rr.Body.String())
	var response responseBody
	err := json.NewDecoder(rr.Body).Decode(&response)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Data.Status != "ok" {
		t.Errorf("expected status 'ok', got '%s'", response.Data.Status)
	}
	if response.Data.Env != "test" {
		t.Errorf("expected env 'test', got '%s'", response.Data.Env)
	}
	if response.Data.Version != "0.0.1" {
		t.Errorf("expected version '0.0.1', got '%s'", response.Data.Version)
	}
}
