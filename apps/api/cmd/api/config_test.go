package main

import (
	"strings"
	"testing"
)

const (
	validDBAddr = "postgres://user:s3cretpw@localhost:5432/splitly?sslmode=disable"
	secret      = "s3cretpw"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want config
	}{
		{
			name: "defaults plus valid DB_ADDR",
			env:  map[string]string{"DB_ADDR": validDBAddr},
			want: config{
				addr:    ":8080",
				env:     "development",
				version: version,
				db:      dbConfig{addr: validDBAddr},
			},
		},
		{
			name: "override ADDR and ENV",
			env: map[string]string{
				"ADDR":    ":9090",
				"ENV":     "production",
				"DB_ADDR": validDBAddr,
			},
			want: config{
				addr:    ":9090",
				env:     "production",
				version: version,
				db:      dbConfig{addr: validDBAddr},
			},
		},
		{
			name: "postgresql scheme is accepted",
			env:  map[string]string{"DB_ADDR": "postgresql://user:pw@db:5432/splitly"},
			want: config{
				addr:    ":8080",
				env:     "development",
				version: version,
				db:      dbConfig{addr: "postgresql://user:pw@db:5432/splitly"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)

			got, err := loadConfig()
			if err != nil {
				t.Fatalf("loadConfig() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("loadConfig() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		// every string must appear in the error message
		contains []string
		// no string may appear in the error message
		excludes []string
	}{
		{
			name:     "missing DB_ADDR",
			env:      map[string]string{},
			contains: []string{"DB_ADDR is required"},
			excludes: []string{"invalid DB_ADDR"},
		},
		{
			name:     "ADDR without port",
			env:      map[string]string{"ADDR": "invalid-addr", "DB_ADDR": validDBAddr},
			contains: []string{"ADDR", "invalid-addr"},
			excludes: []string{"DB_ADDR", secret},
		},
		{
			name:     "ADDR port out of range",
			env:      map[string]string{"ADDR": ":99999", "DB_ADDR": validDBAddr},
			contains: []string{"ADDR", "port must be between 1 and 65535"},
			excludes: []string{secret},
		},
		{
			name:     "DB_ADDR is not a URL",
			env:      map[string]string{"DB_ADDR": "invalid-db-addr"},
			contains: []string{"invalid DB_ADDR"},
		},
		{
			name:     "DB_ADDR with wrong scheme never echoes the password",
			env:      map[string]string{"DB_ADDR": "mysql://user:" + secret + "@localhost:3306/splitly"},
			contains: []string{"invalid DB_ADDR"},
			excludes: []string{secret},
		},
		{
			name:     "unparsable DB_ADDR never echoes the password",
			env:      map[string]string{"DB_ADDR": "postgres://user:" + secret + "@local host:5432/splitly"},
			contains: []string{"invalid DB_ADDR"},
			excludes: []string{secret},
		},
		{
			name:     "DB_ADDR without host",
			env:      map[string]string{"DB_ADDR": "postgres://user:" + secret + "@:5432/splitly"},
			contains: []string{"missing database host"},
			excludes: []string{secret},
		},
		{
			name:     "DB_ADDR port out of range",
			env:      map[string]string{"DB_ADDR": "postgres://user:" + secret + "@localhost:99999/splitly"},
			contains: []string{"DB_ADDR", "port must be between 1 and 65535"},
			excludes: []string{secret},
		},
		{
			name:     "several problems are reported together",
			env:      map[string]string{"ADDR": "invalid-addr"},
			contains: []string{"invalid ADDR", "DB_ADDR is required"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)

			got, err := loadConfig()
			if err == nil {
				t.Fatalf("loadConfig() = %+v, want an error", got)
			}
			if got != (config{}) {
				t.Errorf("loadConfig() returned %+v with an error, want the zero config", got)
			}

			msg := err.Error()
			for _, s := range tt.contains {
				if !strings.Contains(msg, s) {
					t.Errorf("error %q does not contain %q", msg, s)
				}
			}
			for _, s := range tt.excludes {
				if strings.Contains(msg, s) {
					t.Errorf("error %q must not contain %q", msg, s)
				}
			}
		})
	}
}

// setEnv sets exactly the given variables for the test. Variables not in the
// map are set to empty, which loadConfig treats as unset.
func setEnv(t *testing.T, vars map[string]string) {
	t.Helper()
	for _, key := range []string{"ADDR", "ENV", "DB_ADDR"} {
		t.Setenv(key, vars[key])
	}
}
