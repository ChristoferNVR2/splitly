//go:build integration

package migrations_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		t.Fatal("DB_URL is required for integration test")
	}

	cfg, err := pgx.ParseConfig(dbURL)
	if err != nil {
		t.Fatal("invalid DB_URL")
	}

	cfg.Database = "postgres"

	adminDB, err := pgx.ConnectConfig(t.Context(), cfg)
	if err != nil {
		t.Fatalf("connecting to postgres: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := adminDB.Close(ctx); err != nil {
			t.Errorf("closing admin database: %v", err)
		}
	})

	dbName := "splitly_test_" + rand.Text()
	quotedName := pgx.Identifier{dbName}.Sanitize()

	_, err = adminDB.Exec(
		t.Context(),
		"CREATE DATABASE "+quotedName,
	)
	if err != nil {
		t.Fatalf("creating test database: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := adminDB.Exec(
			ctx,
			"DROP DATABASE "+quotedName,
		)
		if err != nil {
			t.Errorf("dropping test database: %v", err)
		}
	})

	cfg.Database = dbName

	testDB := stdlib.OpenDB(*cfg)

	t.Cleanup(func() {
		if err := testDB.Close(); err != nil {
			t.Errorf("closing test database: %v", err)
		}
	})

	if err := testDB.PingContext(t.Context()); err != nil {
		t.Fatalf("connecting to test database: %v", err)
	}

	return testDB
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()

	var exists bool

	err := db.QueryRowContext(
		t.Context(),
		`SELECT to_regclass('public.' || $1) IS NOT NULL`,
		name,
	).Scan(&exists)
	if err != nil {
		t.Fatalf("checking table %q existence: %v", name, err)
	}

	return exists
}

func assertTablesExist(
	t *testing.T,
	db *sql.DB,
	tables []string,
	expected bool,
) {
	t.Helper()

	for _, table := range tables {
		if got := tableExists(t, db, table); got != expected {
			t.Errorf(
				"table %q: expected existence %t, got %t",
				table, expected, got,
			)
		}
	}
}

func TestMigrationLifecycle(t *testing.T) {
	db := newTestDB(t)

	tables := []string{
		"users",
		"groups",
		"group_members",
		"expenses",
		"splits",
		"settlements",
	}

	assertTablesExist(t, db, tables, false)

	if err := goose.UpContext(t.Context(), db, "."); err != nil {
		t.Fatalf("migration up: %v", err)
	}

	assertTablesExist(t, db, tables, true)

	if err := goose.DownContext(t.Context(), db, "."); err != nil {
		t.Fatalf("migration down: %v", err)
	}

	assertTablesExist(t, db, tables, false)

	if err := goose.UpContext(t.Context(), db, "."); err != nil {
		t.Fatalf("migration up: %v", err)
	}

	assertTablesExist(t, db, tables, true)
}
