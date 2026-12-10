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
)

func TestErrorResponses(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		target     string
		statusCode int
		message    string
		allow      string
	}{
		{
			name:       "not found error",
			method:     http.MethodGet,
			target:     "/nope",
			statusCode: 404,
			message:    "resource not found",
		},
		{
			name:       "method not allowed error",
			method:     http.MethodPost,
			target:     "/v1/health",
			statusCode: 405,
			message:    "method not allowed",
			allow:      "GET",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, _ := newObservedApp()

			req := httptest.NewRequest(tt.method, tt.target, nil)
			rr := httptest.NewRecorder()

			handler := app.mount()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.statusCode {
				t.Fatalf("status = %d, want %d", rr.Code, tt.statusCode)
			}

			if rr.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("Content-Type = %q, want %q", rr.Header().Get("Content-Type"), "application/json")
			}

			if got := rr.Header().Get("Allow"); got != tt.allow {
				t.Fatalf("Allow = %q, want %q", got, tt.allow)
			}

			expectedBody := `{"error":"` + tt.message + `"}` + "\n"
			if rr.Body.String() != expectedBody {
				t.Fatalf("body = %q, want %q", rr.Body.String(), expectedBody)
			}
		})
	}
}

func TestRecoveredPanicReturnsSafeErrorAndServerContinues(t *testing.T) {
	const secret = "s3cret"

	app, logs := newObservedApp()
	app.config = config{
		env:     "test",
		version: "test",
	}
	h := app.mount()
	h.Get("/panic", func(w http.ResponseWriter, r *http.Request) {
		panic(secret)
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusInternalServerError)
	}

	gotMessage := decodeErrorBody(t, rr)
	if gotMessage != "the server encountered a problem" {
		t.Errorf("error = %q, want generic server error", gotMessage)
	}
	if strings.Contains(rr.Body.String(), secret) {
		t.Error("panic value leaked into response")
	}

	panicEntries := logs.FilterMessage("panic recovered").All()
	if len(panicEntries) != 1 {
		t.Fatalf("got %d panic-recovery entries, want 1", len(panicEntries))
	}
	if id, _ := panicEntries[0].ContextMap()["request_id"].(string); id == "" {
		t.Error("panic-recovery log has no request_id")
	}

	for _, entry := range logs.All() {
		if strings.Contains(fmt.Sprint(entry.Message, entry.ContextMap()), secret) {
			t.Errorf("panic value leaked into logs: %v", entry.ContextMap())
		}
	}

	health := httptest.NewRecorder()
	h.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status after panic = %d, want %d", health.Code, http.StatusOK)
	}
}

func TestRecoveredRuntimePanicLogsItsMessage(t *testing.T) {
	app, logs := newObservedApp()
	handler := middleware.RequestID(app.recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]int
		m["key"] = 1 // runtime error: assignment to entry in nil map
	})))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/test", nil))

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusInternalServerError)
	}

	entries := logs.FilterMessage("panic recovered").All()
	if len(entries) != 1 {
		t.Fatalf("got %d panic-recovery entries, want 1", len(entries))
	}
	got, _ := entries[0].ContextMap()["panic"].(string)
	if !strings.Contains(got, "assignment to entry in nil map") {
		t.Errorf("logged panic = %q, want the runtime error message", got)
	}
}

func TestPanicAfterResponseStartedAbortsInsteadOfAppendingJSON(t *testing.T) {
	app, logs := newObservedApp()
	handler := middleware.RequestID(app.recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("partial"))
		panic("boom")
	})))

	rr := httptest.NewRecorder()

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/test", nil))
	}()

	if recovered != http.ErrAbortHandler {
		t.Fatalf("recovered = %v, want http.ErrAbortHandler", recovered)
	}
	if rr.Body.String() != "partial" {
		t.Errorf("body = %q, want only the partial response, no appended error JSON", rr.Body.String())
	}
	if n := logs.FilterMessage("panic recovered").Len(); n != 1 {
		t.Errorf("got %d panic-recovery entries, want 1", n)
	}
}

func TestAbortHandlerPanicPassesThroughUnlogged(t *testing.T) {
	app, logs := newObservedApp()
	handler := app.recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/test", nil))
	}()

	if recovered != http.ErrAbortHandler {
		t.Fatalf("recovered = %v, want http.ErrAbortHandler", recovered)
	}
	if logs.Len() != 0 {
		t.Errorf("got %d log entries, want none for a deliberate abort", logs.Len())
	}
}

// decodeErrorBody returns the message of a {"error": "..."} response body.
func decodeErrorBody(t *testing.T, rr *httptest.ResponseRecorder) string {
	t.Helper()

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v (body %q)", err, rr.Body.String())
	}
	return body.Error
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

	gotMessage := decodeErrorBody(t, rr)
	if gotMessage != "the server encountered a problem" {
		t.Errorf("error response = %q, want generic message", gotMessage)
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
