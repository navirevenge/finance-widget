# contract

The response format for `GET /v1/dashboard`, shared by the Go API and the Swift app.

| File | What it is |
|---|---|
| `dashboard.sample.json` | The fixture. The Go API serves it (#4) and the Swift tests decode it (#5). |
| `dashboard.schema.json` | JSON Schema (2020-12) for the response. CI validates the fixture against it, and the Go golden test validates the API's actual response against it (#4). |

A byte-for-byte copy of the fixture is bundled in the app at `FinanceKit/Sources/FinanceKit/Resources/sample.json` and is shown on first launch. CI fails if the two differ, so after editing the fixture run:

```sh
cp contract/dashboard.sample.json FinanceKit/Sources/FinanceKit/Resources/sample.json
```

## Rules

- **Money is integer cents** (`int64` in Go, `Int` in Swift), never floats. Formatting to `$1,275.00` happens only on screen.
- **Totals are never stored.** Every total is the sum of its rows. Changing `capone` from `59100` to `37500` makes the paycheck total $3,400 with nothing else to edit.
- **`components` break a row down and don't count toward the total.** Robinhood's $1,500 is shown as General savings $1,000 + Mac $500, but it is added once.
- **Unknown fields are rejected** (`additionalProperties: false`). Adding a field means updating the fixture and the schema together. A breaking change bumps `schemaVersion`.
- **Checked in code, not in the schema:** ids are unique within each list, and components add up to no more than their row (Go validation in #4, Swift tests in #5).

## Fields

| Field | Type | Notes |
|---|---|---|
| `schemaVersion` | integer | Currently `1`. |
| `generatedAt` | string, RFC 3339 date-time | When the data was produced, e.g. `2026-11-29T15:00:00Z`. |
| `dataLabel` | string | Shown in the UI, e.g. `Sample data`. |
| `balances.accounts[]` | array | One entry per account. |
| `balances.accounts[].id` | string, `^[a-z][a-z0-9-]*$` | Stable id, e.g. `chase`. |
| `balances.accounts[].name` | string | Display name. |
| `balances.accounts[].balanceCents` | integer ≥ 0 | Current balance. |
| `spending.periodLabel` | string | e.g. `Nov 1 – Nov 28 (sample)`. |
| `spending.categories[]` | array | One entry per category. |
| `spending.categories[].id` | string, `^[a-z][a-z0-9-]*$` | e.g. `groceries`. |
| `spending.categories[].name` | string | Display name. |
| `spending.categories[].amountCents` | integer ≥ 0 | Spent in the period. |
| `allocation.periodLabel` | string | e.g. `Per biweekly paycheck`. |
| `allocation.rows[]` | array, at least 1 | How one paycheck is split. |
| `allocation.rows[].id` | string, `^[a-z][a-z0-9-]*$` | e.g. `capone`. |
| `allocation.rows[].account` | string | Destination account. |
| `allocation.rows[].amountCents` | integer ≥ 0 | Amount sent each paycheck. |
| `allocation.rows[].purpose` | string | What the money is for. |
| `allocation.rows[].components[]` | array, optional, at least 1 if present | Breakdown of the row; not added to the total. |
| `allocation.rows[].components[].label` | string | e.g. `Mac`. |
| `allocation.rows[].components[].amountCents` | integer ≥ 0 | Part of the row's amount. |

## Current allocation (per $3,616 paycheck)

| id | Account | Amount | Purpose |
|---|---|---|---|
| `chase` | Chase Checking | $1,275.00 | Bills, groceries, gas |
| `rh` | Robinhood Savings | $1,500.00 (General savings $1,000 + Mac $500) | Savings |
| `capone` | Capital One Checking | $591.00 | Spending + card payoff |
| `varo` | Varo Checking | $250.00 | Brokerage transfers |

Balances and spending are made-up sample values.
