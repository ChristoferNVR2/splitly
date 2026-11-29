# Glossary

Words used in code, tables, types and docs. Use these names exactly. Add a term here before it becomes a table or type name.

| Term | Definition | Not to be confused with |
| --- | --- | --- |
| **User** | A person with an account (email, password). Exists independently of any group. | Member |
| **Group** | A set of people sharing expenses in one currency (e.g. "Portugal Summer Trip"). | |
| **Member** | A user's membership in one group (`group_members` row): has a role and a status. Money records reference members, not users. | User |
| **Role** | `admin` or `member`. The group creator is an admin; there can be several. | |
| **Active / inactive** | Membership status. A member who leaves becomes inactive; the row stays so history and balances stay intact. | Deleted |
| **Currency** | The single ISO-style 3-letter code (e.g. `EUR`) of a group. No conversion. | |
| **Minor units** | Money as integer cents (`int64`, `BIGINT`). €10.99 is `1099`. | Floats |
| **Expense** | Money spent on something shared: group, payer, amount, description, category, date. | Settlement |
| **Payer** | The member who actually paid an expense. May or may not participate in it. | Participant |
| **Participant** | A member who is allocated a share of an expense. | Payer |
| **Split / share** | One participant's allocated amount of one expense (`splits` row). At most one per member per expense; always > 0. | Expense |
| **Equal split** | Amount divided evenly among participants; remainder cents distributed deterministically. | |
| **Custom split** | Client-specified amount per participant; must sum exactly to the expense amount. | |
| **Balance** | A member's net position: `paid − shares + settlements sent − settlements received` (confirmed settlements only). Positive = is owed, negative = owes. Always derived, never stored. | Debt to one person |
| **Settlement** | A recorded payment from one member to another that reduces balances. Lifecycle: `pending`, `confirmed`, `canceled`. Only `confirmed` affects balances. | Expense, suggestion |
| **Suggested settlement** | A computed proposal of the fewest transfers that would zero all balances. Not stored, not a payment. | Settlement |
| **Settled** | A member whose balance is zero. | |
| **Invariant (zero-sum)** | The balances of all members of a group always sum to zero. | |
| **Ledger** | The financial records (expenses, splits, confirmed settlements) from which balances are derived. | |
| **Registrar** | The member who entered an expense; any member may. Not stored in the MVP. | Payer |

## Spelling

`canceled` with one "l", everywhere.