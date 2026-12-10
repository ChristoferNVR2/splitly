package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func newObservedApp() (*application, *observer.ObservedLogs) {
	core, logs := observer.New(zap.InfoLevel)
	return &application{logger: zap.New(core).Sugar()}, logs
}

func TestRequestLoggerRoutedRequests(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int64
	}{
		{
			name:       "logs one complete line",
			path:       "/v1/health",
			wantStatus: http.StatusOK,
		},
		{
			name:       "logs the real status",
			path:       "/nope",
			wantStatus: http.StatusNotFound,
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

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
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
			if entry.ContextMap()["method"] != http.MethodGet {
				t.Errorf("method = %v, want %s", entry.ContextMap()["method"], http.MethodGet)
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

func TestInternalServerErrorLogsErrorButDoesNotExposeIt(t *testing.T) {
	const secret = "s3cret"

	app, logs := newObservedApp()
	handler := middleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.internalServerError(w, r, errors.New(secret))
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rr.Body.String(), secret) {
		t.Errorf("response exposed internal error: %s", rr.Body.String())
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error != "the server encountered a problem" {
		t.Errorf("error response = %q, want generic message", body.Error)
	}

	entries := logs.FilterMessage("internal server error").All()
	if len(entries) != 1 {
		t.Fatalf("got %d internal-error log entries, want 1", len(entries))
	}
	fields := entries[0].ContextMap()
	if fields["error"] != secret {
		t.Errorf("logged error = %v, want %q", fields["error"], secret)
	}
	if id, _ := fields["request_id"].(string); id == "" {
		t.Error("internal-error log has no request_id")
	}
}
