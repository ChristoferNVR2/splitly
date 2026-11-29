# ADR 0004: Members leave by becoming inactive

Status: accepted

## Context

Deleting memberships would break history, and a departure while debts exist complicates settlement.

## Decision

Leaving sets the membership to `inactive`; rows are never deleted. A member may leave only when every member's balance in the group is zero, checked in one transaction. Inactive members stay in historical balances.

## Consequences

Needs a locking strategy for the check (open). Composite FKs don't check active status, so the service must.
