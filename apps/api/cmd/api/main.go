package main

import (
	"github.com/ChristoferNVR2/splitly/apps/api/internal/env"
	"go.uber.org/zap"
)

var version = "0.0.1"

func main() {
	cfg := config{
		addr:    env.GetString("ADDR", ":8080"),
		env:     env.GetString("ENV", "development"),
		version: version,
	}
	logger := zap.Must(zap.NewProduction()).Sugar()

	app := &application{
		config: cfg,
		logger: logger,
	}

	mux := app.mount()

	if err := app.run(mux); err != nil {
		logger.Fatal(err)
	}
}
