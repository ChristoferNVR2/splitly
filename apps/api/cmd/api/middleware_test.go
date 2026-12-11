package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func newObservedApp() (*application, *observer.ObservedLogs) {
	core, logs := observer.New(zap.InfoLevel)
	return &application{
		logger: zap.New(core).Sugar(),
		db:     &fakePinger{},
	}, logs
}

func TestRequestLoggerRoutedRequests(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int64
	}{
		{
			name:       "logs one complete line",
			method:     http.MethodGet,
			path:       "/v1/health",
			wantStatus: http.StatusOK,
		},
		{
			name:       "logs the real status",
			method:     http.MethodGet,
			path:       "/nope",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "logs a method not allowed",
			method:     http.MethodPost,
			path:       "/v1/health",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, logs := newObservedApp()
			app.config = config{
				env:     "test",
				version: "test",
			}
			handler := app.mount()

			req := httptest.NewRequest(tt.method, tt.path, nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			entries := logs.All()
			if len(entries) != 1 {
				t.Fatalf("got %d log entries, want 1", len(entries))
			}

			entry := entries[0]
			if entry.Level != zap.InfoLevel {
				t.Errorf("level = %v, want %v", entry.Level, zap.InfoLevel)
			}
			if entry.Message != "request completed" {
				t.Errorf("message = %q, want \"request completed\"", entry.Message)
			}
			if id, _ := entry.ContextMap()["request_id"].(string); id == "" {
				t.Error("request_id is empty, want a value")
			}
			if entry.ContextMap()["method"] != tt.method {
				t.Errorf("method = %v, want %s", entry.ContextMap()["method"], tt.method)
			}
			if entry.ContextMap()["path"] != tt.path {
				t.Errorf("path = %v, want %s", entry.ContextMap()["path"], tt.path)
			}
			if entry.ContextMap()["status"] != tt.wantStatus {
				t.Errorf("status = %v, want %d", entry.ContextMap()["status"], tt.wantStatus)
			}
			if entry.ContextMap()["duration"] == nil {
				t.Error("duration is missing")
			}
		})
	}
}

func TestRequestLoggerUnroutedRequests(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.Handler
		wrap       func(*application, http.Handler) http.Handler
		wantStatus int64
	}{
		{
			name:    "silent handler counts as 200",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
			wrap: func(app *application, handler http.Handler) http.Handler {
				return app.requestLogger(handler)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "panic is logged as 500",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				panic("test panic")
			}),
			wrap: func(app *application, handler http.Handler) http.Handler {
				return app.requestLogger(app.recoverer(handler))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, logs := newObservedApp()
			handler := tt.wrap(app, tt.handler)

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			entries := logs.FilterMessage("request completed").All()
			if len(entries) != 1 {
				t.Fatalf("got %d log entries, want 1", len(entries))
			}

			gotStatus, ok := entries[0].ContextMap()["status"].(int64)
			if !ok {
				t.Fatalf("status has type %T, want int64", entries[0].ContextMap()["status"])
			}
			if gotStatus != tt.wantStatus {
				t.Errorf("status = %d, want %d", gotStatus, tt.wantStatus)
			}
		})
	}
}

func TestRequestLoggerDoesNotLogSecrets(t *testing.T) {
	app, logs := newObservedApp()

	req := httptest.NewRequest(http.MethodGet, "/v1/health?token=s3cret-query",
		strings.NewReader("s3cret-body"))
	req.Header.Set("Authorization", "Bearer s3cret-header")
	rr := httptest.NewRecorder()
	app.mount().ServeHTTP(rr, req)

	if logs.Len() == 0 {
		t.Fatal("got no log entries, want at least 1")
	}
	for _, e := range logs.All() {
		line := fmt.Sprint(e.Message, e.ContextMap())
		if strings.Contains(line, "s3cret") {
			t.Errorf("secret leaked into log: %s", line)
		}
	}
}
