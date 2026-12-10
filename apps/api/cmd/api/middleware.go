package main

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

func (app *application) requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()

		defer func() {
			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}
			app.logger.Infow("request completed",
				"request_id", middleware.GetReqID(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"status", status,
				"duration", time.Since(start),
			)
		}()
		next.ServeHTTP(ww, r)
	})
}

func (app *application) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}
			app.logger.Errorw("panic recovered",
				"request_id", middleware.GetReqID(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"panic", describePanic(recovered),
			)
			if ww.Status() != 0 {
				panic(http.ErrAbortHandler)
			}
			app.writeErrorResponse(ww, r, http.StatusInternalServerError, "the server encountered a problem")
		}()

		next.ServeHTTP(ww, r)
	})
}

// describePanic returns what is safe to log about a recovered panic value.
// Runtime errors (nil map, index out of range, ...) carry only types and
// numbers, so their message is kept. Any other value may hold request data or
// secrets, so only its type is logged.
func describePanic(v any) string {
	if err, ok := v.(runtime.Error); ok {
		return err.Error()
	}

	return fmt.Sprintf("%T", v)
}
