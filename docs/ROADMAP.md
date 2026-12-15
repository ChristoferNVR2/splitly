# Roadmap and scope

## MVP scope

1. Register, login, profile, JWT auth
2. Groups and membership management
3. Expenses (create, list, detail, edit, delete/void, filter by date/member/category)
4. Equal and custom splits
5. Group balances
6. Settlements: create, confirm, cancel, history (suggestions: see DECISIONS.md O8)
7. Automated tests
8. API docs (OpenAPI)
9. Docker Compose
10. CI (checks run on every pull request from Milestone 1; the full pipeline stays in Milestone 8)

## Out of scope (v1)

Multiple currencies per group, currency conversion, recurring expenses, receipt uploads, email invitations, push or real-time notifications, payment gateway, frontend (React later), AI categorization, cross-group reconciliation, Redis caching and background jobs.

## Milestones

Each milestone should leave the project working.

| # | Milestone | Content |
| --- | --- | --- |
| 0 | Domain definition | Financial model on paper: expense, splits, balances, settlements, edit/delete behavior |
| 1 | Foundation | **Done.** Setup, config, DB, migrations, health check, logging, error handling, Docker Compose |
| 2 | Users and auth | **Current.** Register, login, hashing, JWT middleware |
| 3 | Groups and membership | CRUD, members, authorization, roles |
| 4 | Expense engine | Create/edit/delete, equal and custom splits, validation, categories |
| 5 | Balance engine | Derived balances, rounding, edge cases |
| 6 | Settlement engine | Lifecycle, history, debt simplification, consistency |
| 7 | Advanced backend | Redis, caching, rate limiting, concurrency, idempotency, background jobs |
| 8 | Production readiness | Full CI pipeline (image builds, deploys; basic checks start in Milestone 1), integration tests, Swagger, observability, deployment, security review |

Financial logic comes first; infrastructure is introduced only when it solves an identified problem.

## Current progress

Done: scope, domain model, business rules, initial schema, initial query-driven indexes. Milestone 1 (foundation): health check, configuration, logging, error responses, PostgreSQL connection, initial migration, Docker Compose, CI on every pull request, branch protection.
In progress: Milestone 2 (users and auth).
Still open from the domain work: the questions in [DECISIONS.md](DECISIONS.md) (Open), including index validation (O13). Each is settled in the milestone that needs it, for example O14 (password hashing) in Milestone 2.

## Definition of done (MVP)

- [ ] Users can register and authenticate
- [ ] Users can create and manage groups
- [ ] Group members can be managed safely
- [ ] Members can record expenses
- [ ] Equal and custom splits work correctly
- [ ] Expenses can be edited and deleted (or voided; see O4)
- [ ] Balances are accurate
- [ ] Settlement recommendations are generated (see O8)
- [ ] Settlements can be recorded and reversed under defined rules
- [ ] Users cannot access other groups' data
- [ ] Financial calculations have comprehensive tests
- [ ] Transactions protect atomic operations
- [ ] API documentation exists
- [ ] Runs via Docker Compose
- [ ] CI runs tests automatically

## Process

Define → Design → Implement (user writes code, agent reviews) → Test (happy paths, edge cases, invalid input, later concurrency) → Ship (containerize, document, deploy, portfolio-ready).
