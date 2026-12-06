package main

import (
	"net/http"
)

type healthCheckResponse struct {
	Status  string `json:"status"`
	Env     string `json:"env"`
	Version string `json:"version"`
}

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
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
