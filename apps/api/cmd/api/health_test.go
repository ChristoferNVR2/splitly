package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
)

type fakePinger struct {
	err   error
	block bool
}

func (f *fakePinger) Ping(ctx context.Context) error {
	if f.block {
		<-ctx.Done()
		return ctx.Err()
	}

	return f.err
}

func newHealthTestApp(db dbPinger) *application {
	return &application{
		config: config{
			addr:    ":8080",
			env:     "test",
			version: "test-version",
			db:      dbConfig{pingTimeout: 50 * time.Millisecond},
		},
		logger: zap.NewNop().Sugar(),
		db:     db,
	}
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name   string
		pinger *fakePinger
		status int
	}{
		{
			name:   "database reachable",
			pinger: &fakePinger{},
			status: http.StatusOK,
		},
		{
			name:   "database error",
			pinger: &fakePinger{err: errors.New("dial tcp: 10.0.0.5:5432: secret-host refused")},
			status: http.StatusServiceUnavailable,
		},
		{
			name:   "database hangs",
			pinger: &fakePinger{block: true},
			status: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newHealthTestApp(tt.pinger)

			req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
			rr := httptest.NewRecorder()

			start := time.Now()
			app.mount().ServeHTTP(rr, req)
			elapsed := time.Since(start)

			if rr.Code != tt.status {
				t.Fatalf("status = %d; want %d; body: %s", rr.Code, tt.status, rr.Body.String())
			}

			if elapsed > time.Second {
				t.Errorf("request took %v, want it bounded by the ping timeout", elapsed)
			}

			if tt.status == http.StatusOK {
				assertHealthyBody(t, rr.Body.Bytes())
			} else {
				assertSafeErrorBody(t, rr.Body.String())
			}
		})
	}
}

func assertHealthyBody(t *testing.T, raw []byte) {
	t.Helper()
	var body struct {
		Data healthCheckResponse `json:"data"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	want := healthCheckResponse{Status: "ok", Env: "test", Version: "test-version"}
	if body.Data != want {
		t.Errorf("got %+v, want %+v", body.Data, want)
	}
}

func assertSafeErrorBody(t *testing.T, raw string) {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error == "" {
		t.Error("error message is empty")
	}
	for _, secret := range []string{"secret-host", "10.0.0.5", "5432", "dial tcp", "deadline"} {
		if strings.Contains(raw, secret) {
			t.Errorf("body leaks %q: %s", secret, raw)
		}
	}
}
