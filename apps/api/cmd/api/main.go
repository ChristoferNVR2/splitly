package main

import (
	"github.com/ChristoferNVR2/splitly/apps/api/internal/env"
	"go.uber.org/zap"
)

const version = "0.0.1"

func main() {
	cfg := config{
		addr:   env.GetString("ADDR", ":8080"),
		apiURL: env.GetString("API_URL", "localhost:8080"),
		db: dbConfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5432/splitly?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		env:     env.GetString("ENV", "development"),
		version: version,
	}
	logger := zap.Must(zap.NewProduction()).Sugar()

	app := &application{
		config: cfg,
		logger: logger,
	}

	mux := app.mount()

	err := app.run(mux)
	if err != nil {
		logger.Fatal(err)
	}
}
