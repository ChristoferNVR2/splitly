# ADR 0003: Balance formula and settlement lifecycle

Status: accepted

## Context

Settlement signs are easy to get backwards: an earlier "correction" in the design notes (`+ received - paid`) was itself wrong and was reverted. The test that settles it: a debtor at −30 who pays 30 must end at 0. Settlements are records of payments made outside the app; Splitly moves no money.

## Decision

Balance = P − S + T_sent − T_received (positive = is owed money), with only `confirmed` settlements counted. Settlement statuses: `pending`, `confirmed`, `canceled` (spelled with one l). Settlements reference member IDs.

## Consequences

Zero-sum invariant (all balances sum to 0) must be tested. Who may confirm a settlement is still open.