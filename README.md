# Splitly

Splitly is a Go backend API for shared expenses. Groups of people (trips, roommates, dinners) record who paid and who owes what; Splitly derives each member's balance and tracks settlements. It records debts; it never moves money.

**Status:** Milestone 1 (foundation) in progress. See [docs/ROADMAP.md](docs/ROADMAP.md).

## Layout

- `apps/api/` — the Go API (entry point in `cmd/api`)
- `docs/` — design docs: [domain](docs/DOMAIN.md), [database](docs/DATABASE.md), [architecture](docs/ARCHITECTURE.md), [decisions](docs/DECISIONS.md), [roadmap](docs/ROADMAP.md)
- `docs/adr/` — [architecture decision records](docs/adr/README.md)
- [GLOSSARY.md](GLOSSARY.md) — the project's vocabulary
- [CLAUDE.md](CLAUDE.md) — instructions for AI coding agents

## Run it

Start Postgres from the repo root:

```sh
docker compose up -d
```

Then run the API with Go:

```sh
cd apps/api
go run ./cmd/api
```

Or with [air](https://github.com/air-verse/air) for live reload (config in `apps/api/.air.toml`):

```sh
cd apps/api
air
```

The API listens on `:8080` (override with `ADDR`) and so far only serves a health check:

```sh
curl localhost:8080/v1/health
# {"data":{"status":"ok","env":"development","version":"0.0.1"}}
```

## Checks

CI runs these on every pull request to `dev`, `test` and `prod`, and on every push to them. Run the same checks locally from `apps/api`:

```sh
cd apps/api
test -z "$(gofmt -l .)"   # formatting: prints nothing when clean
go vet ./...
go mod tidy && git diff --exit-code go.mod go.sum   # go.mod and go.sum are tidy
go test -race ./...
```

## Branching

```text
feature → dev → test → prod
```

- `dev` is the default branch. Open feature pull requests against `dev`; they are squash-merged.
- Promote with pull requests `dev` → `test` and `test` → `prod`, using merge commits.
- `dev`, `test` and `prod` accept changes only through a pull request that passes the `check` CI job. See [ADR 0008](docs/adr/0008-shared-branch-protection.md).

## Stack

Go, Chi, PostgreSQL (pgx, sqlc later), JWT, Docker Compose, OpenAPI, Zap, GitHub Actions.
