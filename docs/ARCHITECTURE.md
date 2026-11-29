# Architecture

```
HTTP request → Middleware → Handler → Service → Repository → PostgreSQL
```

| Layer | Responsibility |
| --- | --- |
| Middleware | Auth (JWT), request IDs, logging; rate limiting later |
| Handler | Parse and validate HTTP input, status codes, response shapes. **No business rules.** |
| Service | Business rules, accounting, transactions, settlement algorithm |
| Repository | SQL (pgx now, sqlc later) |
| Database | Persistence and integrity constraints |

Balance calculation and debt simplification are standalone domain operations, testable without HTTP or a DB where possible (pure functions over balances).

Interfaces exist at real boundaries only (for example service ↔ repository so services can be tested), not everywhere "in case the technology changes".

## Transactions

Use a transaction for any multi-record operation:

- **Create group**: insert group and creator's `admin` membership.
- **Create expense**: validate group and active membership; validate payer is active; validate participants; insert expense; insert splits; verify split sum equals amount; commit. Any failure rolls back everything.
- **Update expense**: replace splits and amount together; the client supplies the intended allocation.
- **Leave group**: verify group and active member; compute all balances; require all zero; mark inactive; commit.

## Concurrency

Transactions give atomicity; locks coordinate concurrent writers. Use pessimistic locking selectively.

- Expense edits: lock the parent row first (`SELECT ... FROM expenses WHERE id = $1 FOR UPDATE`) in every operation that modifies its splits.
- **Open:** locking for group-level operations (leaving a group, confirming settlements). See DECISIONS.md.

Scenarios to test eventually: two simultaneous expenses; two requests confirming/creating the same settlement; editing an expense while balances are requested; a member leaving while an expense is being added.

## Authorization

Only members of a group can access its resources. A user must never see another group's data. Admin-only actions are not fully defined yet (DECISIONS.md).

## Testing priorities

1. Balance and split logic, table-driven (see worked examples in DOMAIN.md).
2. Invariant `sum(balances) == 0` after random or scripted sequences of expenses and confirmed settlements.
3. Rounding: sums always exact.
4. Validation and unhappy paths (wrong group, inactive member, bad split sum).
5. Integration tests against real Postgres.
6. Concurrency tests later.
