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

	logCfg := zap.NewProductionConfig()
	logCfg.Sampling = nil // sampling would drop request lines under load
	logger := zap.Must(logCfg.Build()).Sugar()

	app := &application{
		config: cfg,
		logger: logger,
	}

	mux := app.mount()

	if err := app.run(mux); err != nil {
		logger.Fatal(err)
	}
}
