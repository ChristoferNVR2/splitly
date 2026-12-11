package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

var version = "0.0.1"

const startupPingTimeout = 5 * time.Second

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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	pool, err := pgxpool.New(ctx, cfg.db.url)
	if err != nil {
		return fmt.Errorf("init database pool: %w", err)
	}
	defer pool.Close()

	pingCtx, pingCancel := context.WithTimeout(ctx, startupPingTimeout)
	pingErr := pool.Ping(pingCtx)
	pingCancel()
	if pingErr != nil {
		return fmt.Errorf("cannot reach database: %w", pingErr)
	}

	app := &application{
		config: cfg,
		logger: logger,
		db:     pool,
	}

	return app.run(ctx, app.mount())
}
