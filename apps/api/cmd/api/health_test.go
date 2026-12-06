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
			version: "test-version",
		},
		logger: zap.NewNop().Sugar(),
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rr := httptest.NewRecorder()

	handler := app.mount()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status code 200, got %d", rr.Code)
	}

	t.Logf("response body: %s", rr.Body.String())
	var body struct {
		Data healthCheckResponse `json:"data"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	want := healthCheckResponse{Status: "ok", Env: "test", Version: "test-version"}
	if body.Data != want {
		t.Errorf("got %+v, want %+v", body.Data, want)
	}
}
