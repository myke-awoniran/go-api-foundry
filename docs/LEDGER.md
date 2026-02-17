# Ledger Design Notes

This project implements a **double-entry, append-only ledger** for safe money movement.

## Data model

### `accounts`

- `id` (text, PK)
- `name`
- `type` (`user` | `system`)
- `created_at`

Two system accounts are created automatically (and also inserted via migration):

- `system:external` – “external funding source” (not used directly in the simplified flows)
- `system:treasury` – “bank/treasury” used as the counterparty for deposits and withdrawals

### `ledger_transactions`

An immutable transaction header:

- `id` (text, PK)
- `type` (`deposit` | `withdrawal` | `transfer`)
- `amount` (int64 minor units)
- `currency` (text)
- `idempotency_key` (text, optional)
- `created_at`

### `ledger_entries`

The actual accounting lines. Each transaction writes **two entries** (minimum required):

- `transaction_id` (FK)
- `account_id` (FK)
- `direction` (`debit` | `credit`)
- `amount` (int64 minor units)
- `currency`
- `created_at`

Ledger is append-only: entries are only inserted.

### `idempotency_records`

- `key` (text, PK)
- `status` (`pending` | `completed`)
- `transaction_id` (FK nullable)
- `created_at`

## Consistency & correctness guarantees

### Double-entry balancing

For each operation we create **balanced pairs** of entries:

- **Deposit:** treasury *debit*, user account *credit*
- **Withdrawal:** user account *debit*, treasury *credit*
- **Transfer:** sender *debit*, receiver *credit*

This guarantees `sum(debits) == sum(credits)` per transaction.

### Balance correctness

Balance is **derived** from the ledger:

```
balance = SUM(credit amounts) - SUM(debit amounts)
```

No mutable “balance” column exists, so the ledger remains the source of truth.

### Preventing negative balances (no double-spend)

For withdrawals/transfers we:

1. Lock the involved account rows (`SELECT ... FOR UPDATE`) in deterministic order.
2. Compute current balance inside the same DB transaction.
3. Reject if the balance would go negative.
4. Append the balanced entries.

This makes spending concurrency-safe and prevents double-spending.

### Atomicity

Each money movement is executed in a single database transaction that writes:

- the idempotency record
- the transaction header
- the two ledger entries
- and finally marks the idempotency record as completed

Either all rows are committed, or none are.

### Idempotency

Money movement endpoints require an `Idempotency-Key` header.

- First request creates an `idempotency_records` row and performs the ledger write.
- Retries with the same key return the already-created transaction.

This strategy is safe for client retries and timeouts.

## Trade-offs

- Balance queries are O(number of entries) per account. A snapshot/cached balance table could be added later.
- Concurrency correctness is based on DB transactions + row locks; this is simplest and safest for a take-home.
