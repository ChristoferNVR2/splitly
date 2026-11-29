# Splitly

Splitly is a Go backend API for shared expenses. Groups of people (trips, roommates, dinners) record who paid and who owes what; Splitly derives each member's balance and tracks settlements. It records debts; it never moves money.

**Status:** design phase, implementation not started. See [docs/ROADMAP.md](docs/ROADMAP.md).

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

Or with [air](https://github.com/air-verse/air) for live reload:

```sh
cd apps/api
air --build.cmd "go build -o ./tmp/api ./cmd/api" --build.entrypoint "./tmp/api"
```

The API is still a stub: it exits immediately and doesn't serve anything yet.

## Stack

Go, Chi, PostgreSQL (pgx, sqlc later), JWT, Docker Compose, OpenAPI, Zap, GitHub Actions.
