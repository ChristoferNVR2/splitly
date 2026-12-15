# Decisions

Legend: **Decided** means agreed. **Open** means not decided; don't decide it implicitly in code, raise it. Later decisions supersede earlier ones.

Going forward, decided items live as ADRs in [adr/](adr/); the table below is a summary of what was agreed before ADRs were set up (D1, D3, D4, D6, D7, D8, D9, D10, D12, D13, D14, D15, D16, D21 already have ADRs 0001-0007; later ADRs are not listed here). Open items stay here until decided.

## Decided

| # | Decision | Reason |
| --- | --- | --- |
| D1 | Money is `int64` / `BIGINT` minor units | No float precision errors |
| D2 | One currency per group; no conversion | Keep MVP small |
| D3 | Balances derived, not stored | Avoid inconsistent duplicated state |
| D4 | Balance formula `P - S + T_sent - T_received`, confirmed settlements only | Paying a settlement clears debt, so it raises the sender's balance; an earlier opposite "correction" was wrong |
| D5 | Splitly records debts, doesn't transfer money | Scope |
| D6 | Settlement lifecycle `pending` / `confirmed` / `canceled`; only confirmed affects balances | Distinguish a proposal from a real payment |
| D7 | Settlements use member IDs, not user IDs | They belong to a group |
| D8 | Payer and participants are independent; payer need not participate | Real-world cases (paying for friends' dinner) |
| D9 | Any member can register an expense; no `created_by` on expenses in MVP | Separate admin action from financial roles; audit later |
| D10 | Payer and participants must be **active** members (service check) | Composite FKs only ensure same group |
| D11 | Roles `admin` / `member`; multiple admins; creator is admin | |
| D12 | Leaving = `inactive`, never delete membership | Preserve history |
| D13 | Member may leave only if all group balances are zero | Avoid orphaned obligations |
| D14 | Inactive members still count in historical balances | Invariant must hold |
| D15 | Composite FKs enforce same-group consistency; keep redundant `UNIQUE(id, group_id)` | DB-level integrity |
| D16 | `ON DELETE NO ACTION` on financial relationships | Preserve history |
| D17 | Split-sum check is done in the service within a transaction | CHECK can't aggregate |
| D18 | Lock the expense row (`FOR UPDATE`) when modifying its splits | Serialize conflicting edits |
| D19 | No cross-group reconciliation | Separate financial contexts |
| D20 | Services own rules; handlers stay thin | Testability |
| D21 | pgx first, migrate to sqlc later; no ORM | Learning SQL; financial logic |
| D22 | No Redis/background jobs until a real problem appears | Avoid premature infrastructure |
| D23 | Hiding a group is a frontend preference, not a DB change | Distinct from leaving a group |
| D24 | Spelling is `canceled` | Consistency |

## Open

| # | Question | Notes |
| --- | --- | --- |
| O1 | Expense update semantics: PUT vs PATCH, and how splits are handled when fields are omitted | Principle: never silently invent an allocation |
| O2 | Who can confirm a settlement: receiver only, sender only, or either | |
| O3 | Admin powers: remove members, change roles, archive groups, and under what conditions | Archiving was suggested early on, but the schema has no archive column |
| O4 | Expense deletion: hard delete or void/reversal | The schema has no void/deleted column, so today only hard delete is possible; voiding needs a schema change. Hard delete conflicts with the "preserve history" principle; the initial design assumed delete. Also decide how edits/deletes affect balances already settled |
| O5 | Validate currency against an ISO 4217 list? | The DB check is format only |
| O6 | Locking strategy for leaving a group and confirming settlements | Leaving needs a consistent view of all balances |
| O7 | Equal-split remainder ordering (e.g. by member id, who gets extra cents) | Must be deterministic; example uses first participant |
| O8 | Is suggested-settlement generation (debt simplification) in the MVP? | The initial design says yes; the later MVP list says only "settlement creation, confirmation, history" |
| O9 | Settlement validation: against net balance or against specific person-to-person debt | Net balance is the current recommendation |
| O10 | Idempotency for creating settlements/expenses ("not recorded twice") | Mechanism undecided |
| O11 | Can a `pending` settlement be created for more than the sender's outstanding debt? | Depends on O9 |
| O12 | Group `description` field: in the API example but not in the schema | |
| O13 | Validate balance-query indexes with `EXPLAIN (ANALYZE, BUFFERS)` on representative data | Indexes are created in the schema; only validation remains |
| O14 | Password hashing: bcrypt or Argon2id | Schema uses BYTEA (bcrypt noted) |
| O16 | Expense date: `expenses` only has `created_at`, so no backdating, and the date filter would use `created_at`. Add an `expense_date` column? | Schema gap |
| O15 | Joining a group: only adding by admin? How are users identified (email)? | Email invitations are out of scope |