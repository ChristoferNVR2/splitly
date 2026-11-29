# ADR 0002: Balances are derived, not stored

Status: accepted

## Context

A running balance column would duplicate financial state and can drift from the underlying records.

## Decision

Compute balances from expenses, splits and confirmed settlements. No balance field on `group_members`.

## Consequences

Balance queries must aggregate each source separately before combining (avoid join row multiplication) and start from `group_members`. A cache can come later only with a clear invalidation strategy.
