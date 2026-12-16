# ADR 0011: Joining groups, currencies and the expense date

Status: accepted

## Context

Four open questions in DECISIONS.md (O5, O12, O15, O16) were settled together, because they follow from the existing schema and from the no-email-invitations scope.

## Decision

- **Joining a group (O15).** An admin adds an existing user by exact email. An unknown email returns 404. Invitations by email stay out of scope. The 404 tells a group admin whether an email has an account, which is accepted for the MVP; rate limiting comes in Milestone 7. The rest of the admin powers (O3) are decided in Milestone 3.
- **Group description (O12).** Groups have no `description`. Nothing in the domain uses it, so it is not added.
- **Expense date (O16).** `expenses` gets `expense_date DATE NOT NULL DEFAULT CURRENT_DATE`, so an expense can be backdated, and the date filter uses it. `created_at` stays as the audit timestamp. The migration is part of the first Milestone 4 ticket.
- **Currencies (O5).** A group's currency must be on a hardcoded allowlist of ISO 4217 codes whose minor unit has exactly two decimals, focused on the Americas and Europe. The database format check (`^[A-Z]{3}$`) stays. Currencies with zero or three decimals (JPY, CLP, PYG, KWD) are out of scope, because [ADR 0001](0001-money-as-minor-units.md) stores money as minor units and the split rules assume cents. The list is written by hand and checked against the ISO table, since some currencies people think have cents do not.

## Consequences

The allowlist grows only by editing code, which is fine until a real user needs another currency. Supporting 0 or 3 decimal currencies later needs the minor-unit exponent stored per currency and a new ADR. The index validation question (O13) is not a decision: it becomes a checklist item in the first Milestone 5 balance ticket.
