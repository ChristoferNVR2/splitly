package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/ChristoferNVR2/splitly/apps/api/internal/env"
)

type config struct {
	addr    string
	env     string
	version string
	db      dbConfig
}

type dbConfig struct {
	url         string
	pingTimeout time.Duration
}

const defaultDBPingTimeout = 2 * time.Second

func loadConfig() (config, error) {
	var errs []error

	addr := env.GetString("ADDR", ":8080")
	if err := validateAddr(addr); err != nil {
		errs = append(errs, err)
	}

	envName := env.GetString("ENV", "development")
	if err := validateEnv(envName); err != nil {
		errs = append(errs, err)
	}

	dbURL, err := env.GetRequired("DB_URL")
	if err != nil {
		errs = append(errs, err)
	} else if err := validateDatabaseURL(dbURL); err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return config{}, err
	}

	cfg := config{
		addr:    addr,
		env:     envName,
		version: version,
		db: dbConfig{
			url:         dbURL,
			pingTimeout: defaultDBPingTimeout,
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

func validateEnv(name string) error {
	switch name {
	case "development", "test", "production":
		return nil
	default:
		return fmt.Errorf("invalid ENV %q: must be development, test or production", name)
	}
}

func validateDatabaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("invalid DB_URL: not a valid URL")
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return errors.New("invalid DB_URL: expected postgres:// or postgresql:// URL")
	}
	if u.Hostname() == "" {
		return errors.New("invalid DB_URL: missing database host")
	}

	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return errors.New("invalid DB_URL: port must be between 1 and 65535")
		}
	}

	return nil
}
