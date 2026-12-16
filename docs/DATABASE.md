# Database design

PostgreSQL. Plain SQL via pgx first; sqlc later. Six tables. IDs are `BIGINT GENERATED ALWAYS AS IDENTITY`. Money is `BIGINT` minor units.

**Source of truth:** the migration files in [`apps/api/migrations/`](../apps/api/migrations/), applied with [goose](https://github.com/pressly/goose). The initial schema is `00001_initial_schema.sql`. If this doc and the migrations disagree, the migrations win; update this doc.

## Tables (summary)

| Table | Key columns and rules |
| --- | --- |
| `users` | `name`, `email` (unique), `password_hash` BYTEA |
| `groups` | `name`, `currency` (`^[A-Z]{3}$` check), `created_at`, `created_by` → users. No `description` column. |
| `group_members` | `group_id`, `user_id`, `role` (`member`/`admin`), `joined_at`, `status` (`active`/`inactive`, default `active`). `UNIQUE(group_id, user_id)`, `UNIQUE(id, group_id)` |
| `expenses` | `group_id`, `paid_by_member_id`, `description`, `amount > 0`, `created_at`, `category` (free text, max 50, `NOT NULL`, default `'other'`). `UNIQUE(id, group_id)`. No void/deleted flag. An `expense_date` column is planned for Milestone 4 (ADR 0011). |
| `splits` | `expense_id`, `group_member_id`, `group_id`, `amount > 0`. `UNIQUE(expense_id, group_member_id)` |
| `settlements` | `group_id`, `from_member_id`, `to_member_id`, `amount > 0`, `status` (`pending`/`confirmed`/`canceled`, default `pending`), `created_at`, `confirmed_at` |

Settlement checks: `from_member_id <> to_member_id`; `confirmed_at` is non-null exactly when status is `confirmed`.

Settlements use **member** IDs, not user IDs, because they belong to a group.

## Composite foreign keys

`expenses (paid_by_member_id, group_id)`, `splits (expense_id, group_id)`, `splits (group_member_id, group_id)`, `settlements (from_member_id, group_id)` and `settlements (to_member_id, group_id)` all reference `(id, group_id)` pairs. Without them, a row could claim Group B while pointing at a member or expense of Group A. The `UNIQUE(id, group_id)` constraints are redundant with the PK but required by Postgres for these FKs. Splits carry a denormalized `group_id` on purpose. See ADR 0005.

## Deletion policy

`ON DELETE NO ACTION` (explicit or default) on every relationship; nothing cascades. Financial history must not disappear. See ADR 0004 and 0005.

## What the DB cannot enforce

- `SUM(splits.amount) = expenses.amount` (aggregate across rows). The service enforces it in the transaction. A deferred constraint trigger is a possible later upgrade.
- That payer, participants and settlement members are currently **active**. Composite FKs only guarantee same group.

## Indexes

PKs and UNIQUE constraints already create B-tree indexes. FKs do not. `UNIQUE(group_id, user_id)` does not serve lookups by `user_id` alone.

| Table | Index | Purpose |
| --- | --- | --- |
| group_members | `(user_id, status)` | User's active groups |
| expenses | `(group_id, created_at DESC)` | Expense history |
| expenses | `(group_id, paid_by_member_id) INCLUDE (amount)` | Total paid per member |
| splits | `(group_member_id)` | Expenses involving a member |
| splits | `(group_id, group_member_id) INCLUDE (amount)` | Total owed per member |
| settlements | `(group_id, created_at DESC)` | Settlement history |
| settlements | `(from_member_id)`, `(to_member_id)` | Per-member lookups |
| settlements | `(group_id, from_member_id) INCLUDE (amount) WHERE status = 'confirmed'` | Confirmed sent totals |
| settlements | `(group_id, to_member_id) INCLUDE (amount) WHERE status = 'confirmed'` | Confirmed received totals |

The sender and receiver partial indexes are separate because the two queries group by different columns. All of these exist in the schema; they are **not yet validated** with `EXPLAIN (ANALYZE, BUFFERS)` on representative data. Small tables may legitimately use a seq scan. Indexes cost writes and storage.

## Balance query

Each source is aggregated separately in its own CTE, then joined onto `group_members`, so rows are not multiplied. Starting from `group_members` keeps members with no activity (balance 0) and inactive members.

Formula: `balance = paid - owed + sent - received` (confirmed settlements only; positive = is owed money). See ADR 0003.

```sql
WITH paid_expenses AS (
    SELECT e.paid_by_member_id AS member_id, SUM(e.amount) AS total_paid
    FROM expenses e
    WHERE e.group_id = $1
    GROUP BY e.paid_by_member_id
),
     owed_splits AS (
         SELECT s.group_member_id AS member_id, SUM(s.amount) AS total_owed
         FROM splits s
         WHERE s.group_id = $1
         GROUP BY s.group_member_id
     ),
     sent_settlements AS (
         SELECT st.from_member_id AS member_id, SUM(st.amount) AS total_sent
         FROM settlements st
         WHERE st.group_id = $1 AND st.status = 'confirmed'
         GROUP BY st.from_member_id
     ),
     received_settlements AS (
         SELECT st.to_member_id AS member_id, SUM(st.amount) AS total_received
         FROM settlements st
         WHERE st.group_id = $1 AND st.status = 'confirmed'
         GROUP BY st.to_member_id
     )
SELECT
    gm.id AS member_id,
    COALESCE(pe.total_paid, 0)     AS total_paid,
    COALESCE(os.total_owed, 0)     AS total_owed,
    COALESCE(ss.total_sent, 0)     AS total_sent,
    COALESCE(rs.total_received, 0) AS total_received,
    COALESCE(pe.total_paid, 0)
        - COALESCE(os.total_owed, 0)
        + COALESCE(ss.total_sent, 0)
        - COALESCE(rs.total_received, 0) AS balance
FROM group_members gm
         LEFT JOIN paid_expenses pe ON gm.id = pe.member_id
         LEFT JOIN owed_splits os ON gm.id = os.member_id
         LEFT JOIN sent_settlements ss ON gm.id = ss.member_id
         LEFT JOIN received_settlements rs ON gm.id = rs.member_id
WHERE gm.group_id = $1;
```

Required tests: a confirmed settlement **raises** the sender's balance and lowers the receiver's, and a debtor who pays their full debt ends at exactly 0; pending and canceled settlements change nothing; `SUM(balance) = 0` for the group.