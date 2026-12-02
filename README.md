# payrecon

Daily three-way reconciliation for a card-issuing program — internal ledger,
card-network clearing file, bank settlement statement — plus an AI agent that
investigates breaks over MCP and **proposes** adjustments that a human approves.

> Work in progress. Built in public, one small task at a time.

## Why

Money movement fails in boring, expensive ways: force-posted captures, partial
and over-captures, duplicates, cut-off timing, orphan refunds, fee mismatches.
This project shows how to catch them deterministically, and how to let an
agent help investigate **without ever letting it write to the ledger**.

## Design rules

- Amounts are `int64` minor units with a currency. No floats, anywhere.
- Double-entry ledger; every journal entry balances per currency.
- Posting is idempotent: same key + same content posts once; same key + different content is an error.
- The agent can read and propose. Only the human approval step can post.
- Core packages (`money`, `ledger`, `ingest`, `recon`, `approve`) are hand-written.
  Scaffolding, CLI wiring, the data generator and MCP glue are AI-assisted and reviewed.

## Layout

```
cmd/payrecon        CLI entry point
internal/money      Money type (int64 minor units + currency)
internal/ledger     chart of accounts, journal entries, posting, balances
internal/ingest     clearing file and settlement statement parsers
internal/gen        synthetic data with injected, labelled breaks
internal/recon      matching, tolerances, cut-off, settlement check, break report
internal/mcp        read-only investigation tools + propose-only tool
internal/approve    human approval → posting
```

## Run

```
make check   # go vet + go test -race
```

## Roadmap

| Milestone | Scope | Target |
| --- | --- | --- |
| M1 | Money type, double-entry ledger, card lifecycle entries | 2026-12-09 |
| M2 | Parsers, synthetic data, break injection | 2026-12-16 |
| M3 | Reconciliation engine MVP + `make demo` | 2026-12-23 |
| M4 | MCP server and agent investigation | 2027-01-06 |
| M5 | Human approval, agent evaluation, write-up | 2027-01-13 |

## License

MIT
