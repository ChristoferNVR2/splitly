package main

import (
	"strings"
	"testing"
)

const (
	validDBURL = "postgres://user:s3cretpw@localhost:5432/splitly?sslmode=disable"
	secret     = "s3cretpw"
)

func TestLoadConfig(t *testing.T) {
	// defaultsWith returns the expected config when only DB_URL is set.
	defaultsWith := func(dbURL string) config {
		return config{
			addr:    ":8080",
			env:     "development",
			version: version,
			db: dbConfig{
				url:         dbURL,
				pingTimeout: defaultDBPingTimeout,
			},
		}
	}

	overridden := defaultsWith(validDBURL)
	overridden.addr = ":9090"
	overridden.env = "production"

	tests := []struct {
		name string
		env  map[string]string
		want config
	}{
		{
			name: "defaults plus valid DB_URL",
			env:  map[string]string{"DB_URL": validDBURL},
			want: defaultsWith(validDBURL),
		},
		{
			name: "override ADDR and ENV",
			env: map[string]string{
				"ADDR":   ":9090",
				"ENV":    "production",
				"DB_URL": validDBURL,
			},
			want: overridden,
		},
		{
			name: "postgresql scheme is accepted",
			env:  map[string]string{"DB_URL": "postgresql://user:pw@db:5432/splitly"},
			want: defaultsWith("postgresql://user:pw@db:5432/splitly"),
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
			name:     "missing DB_URL",
			env:      map[string]string{},
			contains: []string{"DB_URL is required"},
			excludes: []string{"invalid DB_URL"},
		},
		{
			name:     "ADDR without port",
			env:      map[string]string{"ADDR": "invalid-addr", "DB_URL": validDBURL},
			contains: []string{"ADDR", "invalid-addr"},
			excludes: []string{"DB_URL", secret},
		},
		{
			name:     "ADDR port out of range",
			env:      map[string]string{"ADDR": ":99999", "DB_URL": validDBURL},
			contains: []string{"ADDR", "port must be between 1 and 65535"},
			excludes: []string{secret},
		},
		{
			name:     "unknown ENV",
			env:      map[string]string{"ENV": "staging", "DB_URL": validDBURL},
			contains: []string{"invalid ENV", "staging"},
			excludes: []string{secret},
		},
		{
			name:     "DB_URL is not a URL",
			env:      map[string]string{"DB_URL": "invalid-db-url"},
			contains: []string{"invalid DB_URL"},
		},
		{
			name:     "DB_URL with wrong scheme never echoes the password",
			env:      map[string]string{"DB_URL": "mysql://user:" + secret + "@localhost:3306/splitly"},
			contains: []string{"invalid DB_URL"},
			excludes: []string{secret},
		},
		{
			name:     "unparsable DB_URL never echoes the password",
			env:      map[string]string{"DB_URL": "postgres://user:" + secret + "@local host:5432/splitly"},
			contains: []string{"invalid DB_URL"},
			excludes: []string{secret},
		},
		{
			name:     "DB_URL without host",
			env:      map[string]string{"DB_URL": "postgres://user:" + secret + "@:5432/splitly"},
			contains: []string{"missing database host"},
			excludes: []string{secret},
		},
		{
			name:     "DB_URL port out of range",
			env:      map[string]string{"DB_URL": "postgres://user:" + secret + "@localhost:99999/splitly"},
			contains: []string{"DB_URL", "port must be between 1 and 65535"},
			excludes: []string{secret},
		},
		{
			name:     "several problems are reported together",
			env:      map[string]string{"ADDR": "invalid-addr"},
			contains: []string{"invalid ADDR", "DB_URL is required"},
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
	for _, key := range []string{"ADDR", "ENV", "DB_URL"} {
		t.Setenv(key, vars[key])
	}
}
