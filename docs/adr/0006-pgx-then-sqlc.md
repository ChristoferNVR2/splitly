# ADR 0006: pgx first, sqlc later

Status: accepted

## Context

The project is for learning SQL and financial logic; no ORM.

## Decision

Write plain SQL through pgx first, then migrate queries to sqlc.

## Consequences

Keep SQL isolated in the repository layer so the migration touches only that layer.
