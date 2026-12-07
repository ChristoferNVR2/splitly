package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/ChristoferNVR2/splitly/apps/api/internal/env"
)

type config struct {
	addr    string
	env     string
	version string
	db      dbConfig
}

type dbConfig struct {
	addr string
}

func loadConfig() (config, error) {
	var errs []error

	addr := env.GetString("ADDR", ":8080")
	if err := validateAddr(addr); err != nil {
		errs = append(errs, err)
	}

	dbAddr, err := env.GetRequired("DB_ADDR")
	if err != nil {
		errs = append(errs, err)
	} else if err := validateDatabaseURL(dbAddr); err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return config{}, err
	}

	cfg := config{
		addr:    addr,
		env:     env.GetString("ENV", "development"),
		version: version,
		db: dbConfig{
			addr: dbAddr,
		},
	}

	return cfg, nil
}

func validateAddr(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid ADDR %q (expected host:port): %w", addr, err)
	}

	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("invalid ADDR %q: port must be between 1 and 65535", addr)
	}

	return nil
}

func validateDatabaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid DB_ADDR: not a valid URL")
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("invalid DB_ADDR: expected postgres:// or postgresql:// URL")
	}
	if u.Hostname() == "" {
		return fmt.Errorf("invalid DB_ADDR: missing database host")
	}

	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid DB_ADDR: port must be between 1 and 65535")
		}
	}

	return nil
}
