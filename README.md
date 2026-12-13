# Splitly

Splitly is a Go backend API for shared expenses. Groups of people (trips, roommates, dinners) record who paid and who owes what; Splitly derives each member's balance and tracks settlements. It records debts; it never moves money.

**Status:** Milestone 1 (foundation) in progress. See [docs/ROADMAP.md](docs/ROADMAP.md).

## Layout

- `apps/api/` — the Go API (entry point in `cmd/api`)
- `docs/` — design docs: [domain](docs/DOMAIN.md), [database](docs/DATABASE.md), [architecture](docs/ARCHITECTURE.md), [decisions](docs/DECISIONS.md), [roadmap](docs/ROADMAP.md)
- `docs/adr/` — [architecture decision records](docs/adr/README.md)
- [GLOSSARY.md](GLOSSARY.md) — the project's vocabulary
- [CLAUDE.md](CLAUDE.md) — instructions for AI coding agents

## Configuration

The API reads its settings from environment variables. Set them up once:

```sh
cp .env.example .env          # then set your own database password
cp .envrc.example .envrc      # optional: direnv loads .env for you
direnv allow
```

`.env` and `.envrc` are git-ignored; only the `.example` files are committed. `docker compose` reads `.env` by itself. Without direnv, export the variables in your shell instead (for example `set -a; source .env; set +a`).

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `ADDR` | no | `:8080` | HTTP listen address, as `host:port`. The port must be 1–65535. |
| `ENV` | no | `development` | Must be `development`, `test` or `production`. Reported by `/v1/health`. |
| `DB_URL` | yes | none | PostgreSQL URL, `postgres://user:password@host:5432/dbname?sslmode=disable`. For the local database the user is `admin` and the name is `splitly`. |
| `POSTGRES_PASSWORD` | for Compose | none | Password of the local database. Read by `compose.yaml`, not by the API. Must match the one in `DB_URL`. |

If a required variable is missing or any value is invalid, the API prints every problem to stderr, naming each variable, and exits with code 1. Error messages never include the value of `DB_URL`, because it contains the password.

Postgres applies `POSTGRES_PASSWORD` only when it first creates the data volume. To change it later, run `ALTER USER admin PASSWORD '...'` in the database, or delete the data with `docker compose down -v`.

Keep values in `.env` simple: no spaces, quotes, `$` or `#`.

## Run it

There are two ways to run Splitly. Both need the `.env` file from [Configuration](#configuration).

### Whole stack with Docker Compose

From the repo root:

```sh
docker compose up --build
```

This starts PostgreSQL, applies the migrations once the database is healthy, and then starts the API on `localhost:8080`. The API container gets its `DB_URL` from `compose.yaml` (host `db`), so the `localhost` value in `.env` is ignored. `ENV` is read from `.env`, while `ADDR` is fixed at `:8080` inside the container.

To start from an empty database, run `docker compose down -v` first.

### Database only, API with Go

Start only Postgres from the repo root:

```sh
docker compose up -d db
```

Then run the API with Go (the variables from [Configuration](#configuration) must be set):

```sh
cd apps/api
go run ./cmd/api
```

Or with [air](https://github.com/air-verse/air) for live reload (config in `apps/api/.air.toml`):

```sh
cd apps/api
air
```

Apply the migrations yourself in this mode, see [Migrations](#migrations). Don't run both ways at once: they use the same ports.

With either way, the API listens on `ADDR` (`:8080` by default) and so far only serves a health check:

```sh
curl localhost:8080/v1/health
# {"data":{"status":"ok","env":"development","version":"0.0.1"}}
```

## Migrations

The schema lives in `apps/api/migrations/` and is applied with [goose](https://github.com/pressly/goose), run through `go tool` so nothing needs installing. The Makefile reads `DB_URL` from the repo-level `.env`. With Postgres running (see above), from `apps/api` (the Compose stack already does this for you):

```sh
make migrate-up                  # apply all pending migrations
make migrate-down                # roll back the most recent migration
make migrate-status              # show applied and pending migrations
make migrate-create name=add_foo # create a new migration file
```

To rebuild an empty database, run `make migrate-down` and `make migrate-up` again. See [docs/DATABASE.md](docs/DATABASE.md) for the schema.

Integration tests apply and roll back the migrations and check the constraints against a real Postgres. Run `make test-integration` from `apps/api`. CI runs it too.

## Checks

CI runs these on every pull request to `dev`, `test` and `prod`, and on every push to them. Run the same checks locally from `apps/api`:

```sh
cd apps/api
test -z "$(gofmt -l .)"   # formatting: prints nothing when clean
go vet -tags=integration ./...   # also vets the integration tests
go mod tidy && git diff --exit-code go.mod go.sum   # go.mod and go.sum are tidy
go test -race ./...
make test-integration     # needs Postgres and DB_URL, see Migrations
```

## Branching

```text
feature → dev → test → prod
```

- `dev` is the default branch. Open feature pull requests against `dev`; they are merged with a merge commit, so each commit stays in the history. `git log --first-parent` shows one line per pull request.
- Promote with pull requests `dev` → `test` and `test` → `prod`, using merge commits.
- `dev`, `test` and `prod` accept changes only through a pull request that passes the `check` CI job. See [ADR 0008](docs/adr/0008-shared-branch-protection.md).

## Stack

Go, Chi, PostgreSQL (pgx, sqlc later), JWT, Docker Compose, OpenAPI, Zap, GitHub Actions.
