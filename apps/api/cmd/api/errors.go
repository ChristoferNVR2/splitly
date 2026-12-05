package main

import (
	"net/http"
)

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Errorw("internal server error",
		"method", r.Method,
		"path", r.URL.Path,
		"error", err,
	)

	if writeErr := writeJSONError(w, http.StatusInternalServerError, "the server encountered a problem"); writeErr != nil {
		app.logger.Errorw("failed to write error response",
			"method", r.Method,
			"path", r.URL.Path,
			"error", writeErr,
		)
	}
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Warnw("bad request error", "method", r.Method, "path", r.URL.Path, "error", err)

	if writeErr := writeJSONError(w, http.StatusBadRequest, err.Error()); writeErr != nil {
		app.logger.Errorw("failed to write error response",
			"method", r.Method,
			"path", r.URL.Path,
			"error", writeErr,
		)
	}
}
