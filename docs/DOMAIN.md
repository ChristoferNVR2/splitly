# Domain model — financial core

## Vocabulary

Terms are defined in [GLOSSARY.md](../GLOSSARY.md). Keep **expense**, **split**, **balance** and **settlement** separate: mixing them is the easiest way to get financial logic wrong. An expense is not a debt payment, and a settlement is not a new expense.

## Roles in an expense

- **Payer**: the member who actually paid. Must be an active member of the group.
- **Participants**: members who receive a split. Must be active members of the group.
- Payer and participants are **independent**. The payer need not participate. Example: Alice pays €60, splits are Bob 3000 and Chris 3000, and Alice has no split row.
- **Registrar** (who entered the expense): any group member. Not stored in the MVP (no `created_by` on expenses). An audit trail may come later.

Because `splits.amount > 0`, a member with a zero share has **no split row**.

## Money

- `int64` minor units everywhere internally. Postgres `BIGINT`.
- Currency is per group, one only. Format check `^[A-Z]{3}$` (not a real ISO 4217 validation; see DECISIONS.md).
- No conversion. If someone paid in another currency, they convert manually before recording.

## Splitting

**Equal:** divide `amount` among participants; the remainder (`amount mod n` cents) is distributed one cent at a time, deterministically, so the shares always sum to the amount. Example: 1000 / 3 → 334, 333, 333. The exact ordering rule for who gets the extra cents is **open** (see DECISIONS.md); it must be deterministic and tested.

**Custom:** client supplies an amount per participant; `sum(split.amount) == expense.amount` must hold exactly, otherwise reject.

On update, the backend must not invent a new allocation silently. If the total changes, the client provides the intended allocation and the backend validates it.

## Balance

```
B_i = P_i - S_i + T_sent_i - T_received_i
```

- `P_i`: total of expenses paid by member i
- `S_i`: total of splits allocated to member i
- `T_sent_i`: confirmed settlements where i is the sender (money i paid to others to clear debt)
- `T_received_i`: confirmed settlements where i is the receiver (money others paid to i)

| Balance | Meaning |
| --- | --- |
| > 0 | Member should receive money |
| < 0 | Member owes money |
| = 0 | Settled |

Check of direction: Bob has balance −30 (owes 30) and pays Alice 30 in a confirmed settlement → Bob: −30 + 30 = 0, settled. Alice goes from +60 to 60 − 30 = +30: she is owed less. Paying a settlement **raises** the sender's balance; receiving **lowers** the receiver's. (A debtor who pays off their debt must end at 0.)

**Invariant:** `sum(B_i) = 0` over all members of the group (including inactive ones), provided every expense is fully allocated. A failure means a bug or an incomplete record.

Balances are derived from records, not stored in `group_members`. A cache may come later only with a clear invalidation strategy.

## Settlements

Lifecycle:

| Status | Affects balance |
| --- | --- |
| `pending` | No |
| `confirmed` | Yes |
| `canceled` | No |

Rules: sender ≠ receiver; amount > 0; both members belong to the same group; `confirmed_at` set iff status is `confirmed`.

Suggested settlements (debt simplification, minimizing the number of transfers) are a **computed proposal**, not a recorded payment. They must be a standalone domain function, not logic inside an HTTP handler. Whether they are in the MVP is open (DECISIONS.md).

Cross-group netting is out of scope: groups are separate financial contexts.

## Membership

- Creator becomes `admin` automatically (same transaction as group creation). Multiple admins allowed. Roles: `admin`, `member`.
- Status: `active` / `inactive`. Leaving = marking inactive; the row is never deleted.
- A member may leave **only if every member's balance in the group is zero**. Done in one transaction.
- Inactive members still count in historical balance calculations.
- Hiding a group is a frontend preference and does not touch the DB.

## Rules enforced in the service layer (the DB cannot)

| Rule | Where |
| --- | --- |
| Payer and participants are **active** members | Service |
| Split total equals expense amount | Service + transaction |
| Equal-split remainder is deterministic | Service |
| Group creator becomes admin | Service + transaction |
| Leave only when all balances are zero | Service + transaction |
| Expense updates keep splits consistent | Service + transaction |
| Concurrent changes don't break invariants | Transaction + locking |
| Archived groups reject new expenses (if archiving is adopted) | Service |

Composite FKs guarantee a member belongs to the group, not that they are currently active.

## Worked examples (use as test fixtures)

**Equal split.** Alice pays 9000 for dinner, shared by Alice, Bob, Chris. Shares 3000 each. Balances: Alice +6000, Bob −3000, Chris −3000. Settle: Bob→Alice 3000, Chris→Alice 3000.

**Custom split.** Alice pays 12000 for groceries; shares Alice 2000, Bob 7000, Chris 3000. Balances: Alice +10000, Bob −7000, Chris −3000.

**Multiple expenses (both above).** Total paid: Alice 21000. Total shares: Alice 5000, Bob 10000, Chris 6000. Balances: Alice +16000, Bob −10000, Chris −6000. Sum = 0.

**Three payers.** Alice pays 12000, Bob 6000, Chris 3000, all equal across three (7000 each). Balances: Alice +5000, Bob −1000, Chris −4000. Settle: Chris→Alice 4000, Bob→Alice 1000.

**Rounding.** 1000 split three ways → 334 + 333 + 333 = 1000.

**Payer not participating.** Alice pays 6000; Bob 3000, Chris 3000. Alice +6000, Bob −3000, Chris −3000.