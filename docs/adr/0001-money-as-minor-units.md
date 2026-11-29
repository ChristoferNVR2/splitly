# ADR 0001: Money as integer minor units

Status: accepted

## Context

Floating point cannot represent decimal money exactly.

## Decision

Store and compute all money as `int64` minor units (`BIGINT` in Postgres). The API accepts decimal strings like "10.99" and converts at the edge.

## Consequences

Splits need a deterministic remainder rule so shares always sum to the total (1000 / 3 = 334 + 333 + 333). Never use floats near money.
