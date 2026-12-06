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

	app.writeErrorResponse(w, r, http.StatusInternalServerError, "the server encountered a problem")
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Warnw("bad request error",
		"method", r.Method,
		"path", r.URL.Path,
		"error", err,
	)

	app.writeErrorResponse(w, r, http.StatusBadRequest, err.Error())
}
