# ADR 0007: Payer and participants are independent roles

Status: accepted

## Context

A friend may pay a dinner they don't eat.

## Decision

The payer need not be a participant; a member with no share simply has no split row (splits are > 0). Both must be active members of the group. Any member may register an expense; no `created_by` in the MVP.

## Consequences

Balances account for the payer via P_i even without a split. An audit trail can be added later.
