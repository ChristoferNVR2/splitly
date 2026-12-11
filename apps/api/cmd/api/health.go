package main

import (
	"context"
	"net/http"
)

type healthCheckResponse struct {
	Status  string `json:"status"`
	Env     string `json:"env"`
	Version string `json:"version"`
}

type dbPinger interface {
	Ping(ctx context.Context) error
}

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), app.config.db.pingTimeout)
	defer cancel()

	if err := app.db.Ping(ctx); err != nil {
		app.serviceUnavailableResponse(w, r, err)
		return
	}

	data := healthCheckResponse{
		Status:  "ok",
		Env:     app.config.env,
		Version: app.config.version,
	}

	if err := jsonResponse(w, http.StatusOK, data); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
