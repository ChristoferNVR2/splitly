//go:build integration

package migrations_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	sqlstateUniqueViolation = "23505"
	sqlstateCheckViolation  = "23514"
)

func assertConstraintViolation(
	t *testing.T,
	err error,
	code string,
	constraint string,
) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected a violation of %q", constraint)
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("expected PostgreSQL error, got %v", err)
	}

	if pgErr.Code != code {
		t.Fatalf(
			"expected SQLSTATE %s, got %s: %s",
			code, pgErr.Code, pgErr.Message,
		)
	}

	if pgErr.ConstraintName != constraint {
		t.Fatalf(
			"expected constraint %q, got %q",
			constraint, pgErr.ConstraintName,
		)
	}
}

func TestCheckConstraints(t *testing.T) {
	db := newMigratedTestDB(t)
	f := seedFixtures(t, db)

	const insertGroupWithCurrency = `
		INSERT INTO groups (name, currency, created_by)
		VALUES ('Trip', $1, (SELECT id FROM users LIMIT 1))
	`

	const insertMembershipWith = `
		INSERT INTO group_members (group_id, user_id, role, status)
		VALUES (
			$1,
			(SELECT id FROM users WHERE email = 'bob@example.com'),
			$2,
			$3
		)
	`

	const insertExpenseWithAmount = `
		INSERT INTO expenses (
			group_id, paid_by_member_id, description, amount, category
		)
		VALUES ($1, $2, 'Dinner', $3, 'food')
	`

	const insertSplitWithAmount = `
		INSERT INTO splits (group_id, expense_id, group_member_id, amount)
		VALUES ($1, $2, $3, $4)
	`

	const insertSettlementWith = `
		INSERT INTO settlements (
			group_id,
			from_member_id,
			to_member_id,
			amount,
			status,
			confirmed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	tests := []struct {
		name       string
		query      string
		args       []any
		constraint string
	}{
		{
			name:       "currency in lowercase",
			query:      insertGroupWithCurrency,
			args:       []any{"pen"},
			constraint: "currency_format",
		},
		{
			name:       "currency too short",
			query:      insertGroupWithCurrency,
			args:       []any{"PE"},
			constraint: "currency_format",
		},
		{
			name:       "unknown membership role",
			query:      insertMembershipWith,
			args:       []any{f.groupB, "owner", "active"},
			constraint: "valid_membership_role",
		},
		{
			name:       "unknown membership status",
			query:      insertMembershipWith,
			args:       []any{f.groupB, "member", "banned"},
			constraint: "valid_membership_status",
		},
		{
			name:       "expense amount of zero",
			query:      insertExpenseWithAmount,
			args:       []any{f.groupA, f.aliceA, 0},
			constraint: "expenses_amount_check",
		},
		{
			name:       "expense amount negative",
			query:      insertExpenseWithAmount,
			args:       []any{f.groupA, f.aliceA, -1},
			constraint: "expenses_amount_check",
		},
		{
			name:       "split amount of zero",
			query:      insertSplitWithAmount,
			args:       []any{f.groupA, f.expenseA, f.bobA, 0},
			constraint: "splits_amount_check",
		},
		{
			name:       "settlement amount of zero",
			query:      insertSettlementWith,
			args:       []any{f.groupA, f.aliceA, f.bobA, 0, "pending", nil},
			constraint: "settlements_amount_check",
		},
		{
			name:       "settlement to the same member",
			query:      insertSettlementWith,
			args:       []any{f.groupA, f.aliceA, f.aliceA, 500, "pending", nil},
			constraint: "not_self_settlement",
		},
		{
			// valid_settlement_confirmation also rejects any unknown
			// status, and Postgres reports check constraints in
			// alphabetical order, so it is the one named here.
			name:       "unknown settlement status",
			query:      insertSettlementWith,
			args:       []any{f.groupA, f.aliceA, f.bobA, 500, "paid", nil},
			constraint: "valid_settlement_confirmation",
		},
		{
			name:       "confirmed settlement without confirmation time",
			query:      insertSettlementWith,
			args:       []any{f.groupA, f.aliceA, f.bobA, 500, "confirmed", nil},
			constraint: "valid_settlement_confirmation",
		},
		{
			name:       "pending settlement with confirmation time",
			query:      insertSettlementWith,
			args:       []any{f.groupA, f.aliceA, f.bobA, 500, "pending", "2026-01-01T00:00:00Z"},
			constraint: "valid_settlement_confirmation",
		},
		{
			name:       "canceled settlement with confirmation time",
			query:      insertSettlementWith,
			args:       []any{f.groupA, f.aliceA, f.bobA, 500, "canceled", "2026-01-01T00:00:00Z"},
			constraint: "valid_settlement_confirmation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := db.ExecContext(t.Context(), tt.query, tt.args...)

			assertConstraintViolation(
				t, err, sqlstateCheckViolation, tt.constraint,
			)
		})
	}

	t.Run("confirmed settlement with confirmation time is accepted", func(t *testing.T) {
		_, err := db.ExecContext(
			t.Context(),
			insertSettlementWith,
			f.groupA, f.aliceA, f.bobA, 500, "confirmed", "2026-01-01T00:00:00Z",
		)
		if err != nil {
			t.Fatalf("inserting confirmed settlement: %v", err)
		}
	})
}

func TestUniqueConstraints(t *testing.T) {
	db := newMigratedTestDB(t)
	f := seedFixtures(t, db)

	_, err := db.ExecContext(
		t.Context(),
		insertSplit,
		f.groupA, f.expenseA, f.bobA,
	)
	if err != nil {
		t.Fatalf("creating split: %v", err)
	}

	tests := []struct {
		name       string
		query      string
		args       []any
		constraint string
	}{
		{
			name: "user email already taken",
			query: `
				INSERT INTO users (name, email, password_hash)
				VALUES ('Other', 'alice@example.com', 'hash')
			`,
			constraint: "users_email_key",
		},
		{
			name: "user already a member of the group",
			query: `
				INSERT INTO group_members (group_id, user_id, role)
				VALUES (
					$1,
					(SELECT id FROM users WHERE email = 'alice@example.com'),
					'member'
				)
			`,
			args:       []any{f.groupA},
			constraint: "unique_group_user",
		},
		{
			name:       "member already has a split for the expense",
			query:      insertSplit,
			args:       []any{f.groupA, f.expenseA, f.bobA},
			constraint: "unique_expense_member",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := db.ExecContext(t.Context(), tt.query, tt.args...)

			assertConstraintViolation(
				t, err, sqlstateUniqueViolation, tt.constraint,
			)
		})
	}
}

func TestExpenseCategoryDefaultsToOther(t *testing.T) {
	db := newMigratedTestDB(t)
	f := seedFixtures(t, db)

	id := insertID(
		t,
		db,
		`
			INSERT INTO expenses (group_id, paid_by_member_id, description, amount)
			VALUES ($1, $2, 'Taxi', 800)
			RETURNING id
		`,
		f.groupA,
		f.aliceA,
	)

	var category string

	err := db.QueryRowContext(
		t.Context(),
		"SELECT category FROM expenses WHERE id = $1",
		id,
	).Scan(&category)
	if err != nil {
		t.Fatalf("reading category: %v", err)
	}

	if category != "other" {
		t.Errorf("category = %q, want %q", category, "other")
	}
}
