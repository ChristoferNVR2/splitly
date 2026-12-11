package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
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

	if err := run(cfg, logger); err != nil {
		logger.Errorw("server exited with error", "error", err)
		_ = logger.Sync()
		os.Exit(1)
	}
	_ = logger.Sync()
}

func run(cfg config, logger *zap.SugaredLogger) error {
	pool, err := pgxpool.New(context.Background(), cfg.db.url)
	if err != nil {
		return fmt.Errorf("init database pool: %w", err)
	}
	defer pool.Close()

	if err := pingDB(pool); err != nil {
		return fmt.Errorf("cannot reach database: %w", err)
	}

	app := &application{
		config: cfg,
		logger: logger,
		db:     pool,
	}

	return app.run(app.mount())
}

func pingDB(db dbPinger) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return db.Ping(ctx)
}
