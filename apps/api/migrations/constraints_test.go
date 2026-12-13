//go:build integration

package migrations_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pressly/goose/v3"
)

func newMigratedTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db := newTestDB(t)

	if err := goose.UpContext(t.Context(), db, "."); err != nil {
		t.Fatalf("applying migrations: %v", err)
	}

	return db
}

type fixtures struct {
	groupA   int64
	groupB   int64
	aliceA   int64
	bobA     int64
	chrisB   int64
	expenseA int64
	expenseB int64
}

func insertID(
	t *testing.T,
	db *sql.DB,
	query string,
	args ...any,
) int64 {
	t.Helper()

	var id int64

	err := db.QueryRowContext(
		t.Context(), query, args...,
	).Scan(&id)
	if err != nil {
		t.Fatalf("inserting fixture: %v", err)
	}

	return id
}

func seedFixtures(t *testing.T, db *sql.DB) fixtures {
	t.Helper()

	const insertUser = `
        INSERT INTO users (name, email, password_hash)
        VALUES ($1, $2, $3)
        RETURNING id
    `

	alice := insertID(t, db, insertUser,
		"Alice", "alice@example.com", []byte("hash"))

	bob := insertID(t, db, insertUser,
		"Bob", "bob@example.com", []byte("hash"))

	chris := insertID(t, db, insertUser,
		"Chris", "chris@example.com", []byte("hash"))

	const insertGroup = `
		INSERT INTO groups (name, currency, created_by)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	groupA := insertID(t, db, insertGroup, "Group A", "PEN", alice)
	groupB := insertID(t, db, insertGroup, "Group B", "PEN", chris)

	const insertMembership = `
		INSERT INTO group_members (group_id, user_id, role)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	aliceA := insertID(t, db, insertMembership, groupA, alice, "admin")
	bobA := insertID(t, db, insertMembership, groupA, bob, "member")
	chrisB := insertID(t, db, insertMembership, groupB, chris, "admin")

	const insertExpense = `
		INSERT INTO expenses (group_id, paid_by_member_id, description, amount, category)
		VALUES ($1, $2, $3, $4, 'food')
		RETURNING id
	`

	expenseA := insertID(t, db, insertExpense, groupA, aliceA, "Expense A", 1000)
	expenseB := insertID(t, db, insertExpense, groupB, chrisB, "Expense B", 2000)

	return fixtures{
		groupA:   groupA,
		groupB:   groupB,
		aliceA:   aliceA,
		bobA:     bobA,
		chrisB:   chrisB,
		expenseA: expenseA,
		expenseB: expenseB,
	}
}

func assertFKViolation(t *testing.T, err error, constraint string) {
	t.Helper()

	if err == nil {
		t.Fatal("expected a foreign key violation")
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("expected PostgreSQL error, got %v", err)
	}

	if pgErr.Code != "23503" {
		t.Fatalf(
			"expected SQLSTATE 23503, got %s: %s",
			pgErr.Code, pgErr.Message,
		)
	}

	if pgErr.ConstraintName != constraint {
		t.Fatalf(
			"expected constraint %q, got %q",
			constraint, pgErr.ConstraintName,
		)
	}
}

const insertSplit = `
    INSERT INTO splits (
        group_id,
        expense_id,
        group_member_id,
        amount
    )
    VALUES ($1, $2, $3, 1500)
`

const insertSettlement = `
    INSERT INTO settlements (
        group_id,
        from_member_id,
        to_member_id,
        amount
    )
    VALUES ($1, $2, $3, 500)
`

func TestCrossGroupReferences(t *testing.T) {
	db := newMigratedTestDB(t)
	f := seedFixtures(t, db)

	tests := []struct {
		name       string
		query      string
		args       []any
		constraint string
	}{
		{
			name: "expense payer belongs to another group",
			query: `
                INSERT INTO expenses (
                    group_id,
                    paid_by_member_id,
                    description,
                    amount,
                    category
                )
                VALUES ($1, $2, 'Dinner', 3000, 'food')
            `,
			args:       []any{f.groupA, f.chrisB},
			constraint: "expense_payer_same_group",
		},
		{
			name:       "split references expense from another group",
			query:      insertSplit,
			args:       []any{f.groupA, f.expenseB, f.aliceA},
			constraint: "split_expense_same_group",
		},
		{
			name:       "split references group member from another group",
			query:      insertSplit,
			args:       []any{f.groupA, f.expenseA, f.chrisB},
			constraint: "split_member_same_group",
		},
		{
			name:       "settlement sender belongs to another group",
			query:      insertSettlement,
			args:       []any{f.groupA, f.chrisB, f.aliceA},
			constraint: "settlement_sender_same_group",
		},
		{
			name:       "settlement receiver belongs to another group",
			query:      insertSettlement,
			args:       []any{f.groupA, f.aliceA, f.chrisB},
			constraint: "settlement_receiver_same_group",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := db.ExecContext(
				t.Context(),
				tt.query,
				tt.args...,
			)

			assertFKViolation(t, err, tt.constraint)
		})
	}
}

func TestReferencedRowsCannotBeDeleted(t *testing.T) {
	db := newMigratedTestDB(t)
	f := seedFixtures(t, db)

	_, err := db.ExecContext(
		t.Context(),
		`INSERT INTO splits (
            group_id,
            expense_id,
            group_member_id,
            amount
        )
        VALUES ($1, $2, $3, 1000)`,
		f.groupA,
		f.expenseA,
		f.bobA,
	)
	if err != nil {
		t.Fatalf("creating split: %v", err)
	}

	tests := []struct {
		name       string
		query      string
		id         int64
		constraint string
	}{
		{
			name:       "expense referenced by split",
			query:      "DELETE FROM expenses WHERE id = $1",
			id:         f.expenseA,
			constraint: "split_expense_same_group",
		},
		{
			name:       "member referenced as expense payer",
			query:      "DELETE FROM group_members WHERE id = $1",
			id:         f.aliceA,
			constraint: "expense_payer_same_group",
		},
		{
			name:       "member referenced by split",
			query:      "DELETE FROM group_members WHERE id = $1",
			id:         f.bobA,
			constraint: "split_member_same_group",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := db.ExecContext(
				t.Context(), tt.query, tt.id,
			)

			assertFKViolation(t, err, tt.constraint)
		})
	}
}
