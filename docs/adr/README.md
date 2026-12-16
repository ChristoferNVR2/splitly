# Architecture decision records

One short file per decision: `NNNN-title.md`, with Status (accepted / superseded), Context, Decision, Consequences. Never edit an accepted ADR to change its meaning; write a new one that supersedes it.

Open questions that are not yet decided live in [../DECISIONS.md](../DECISIONS.md). When one is decided, add an ADR and remove it from there.

| ADR | Title |
| --- | --- |
| 0001 | Money as integer minor units |
| 0002 | Balances are derived, not stored |
| 0003 | Balance formula and settlement lifecycle |
| 0004 | Members leave by becoming inactive |
| 0005 | Composite foreign keys for group consistency |
| 0006 | pgx first, sqlc later |
| 0007 | Payer and participants are independent roles |
| 0008 | Protect shared branches with rulesets |
| 0009 | Version the API by milestone |
| 0010 | Authentication with bcrypt and a single JWT |
| 0011 | Joining groups, currencies and the expense date |
