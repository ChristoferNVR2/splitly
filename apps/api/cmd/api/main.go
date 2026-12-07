package main

import (
	"fmt"
	"os"

	"go.uber.org/zap"
)

var version = "0.0.1"

func main() {
	cfg, err := loadConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "invalid configuration:\n%v\n", err)
		os.Exit(1)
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
