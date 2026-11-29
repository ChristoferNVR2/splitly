# ADR 0005: Composite foreign keys for group consistency

Status: accepted

## Context

A plain FK would let an expense in Group B reference a member of Group A.

## Decision

Add `UNIQUE(id, group_id)` to `group_members` and `expenses`, and reference `(member_id, group_id)` / `(expense_id, group_id)` from expenses, splits and settlements. Use `ON DELETE NO ACTION` for financial relationships.

## Consequences

The unique constraints are redundant with the PK but required by Postgres for the composite FK. Splits carry a denormalized `group_id` on purpose. The split-sum rule still lives in the service inside a transaction.
