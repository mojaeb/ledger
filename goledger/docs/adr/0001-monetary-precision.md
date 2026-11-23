# ADR 0001: Monetary precision and schema conversion

- Status: Accepted
- Date: 2026-11-21

## Context

Core ledger and invoice fields such as `Transaction.Debit`, `Transaction.Credit`, and `Invoice.Amount` are currently represented as `float64`. The repository also contains quantity and ratio fields, so treating every floating-point value as currency would change valid behavior. The `shopspring/decimal` dependency exists, but the current models do not consistently use it.

## Decision

Do not bulk-convert existing monetary columns as part of foundation work. Keep current persisted types and API behavior until a complete inventory distinguishes currency amounts from quantities, ratios, and calculated report values. New financial behavior must not introduce binary floating-point rounding in ledger balancing; the chosen representation for new persisted money fields must be documented alongside currency precision and rounding rules.

Any conversion of existing columns requires a versioned, reversible migration with a pre-migration backup and a reconciliation report comparing row counts, totals, and debit-credit balance per book. The migration must be tested against a production-shaped copy before release.

## Consequences

- Existing clients and stored values remain compatible while the inventory and reconciliation work is prepared.
- The `float64` ledger representation remains a known risk until the dedicated migration is completed.
- A later ADR must select the exact representation and define rounding at input, tax, allocation, and posting boundaries.
