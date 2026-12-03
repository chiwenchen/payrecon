# payrecon

A small wallet and payments service in Go, built to practise the parts of
payment systems that break in production: retries, timeouts, duplicate and
out-of-order webhooks, partial failures across services, and books that
don't match the PSP's.

> Work in progress. Built in public, one small task at a time.

## What it covers

| Concept | Where |
| --- | --- |
| Money as `int64` minor units + currency | `internal/money` |
| Payment state machine | `internal/payment` |
| Idempotency keys | `internal/idem` |
| Optimistic locking on Postgres | `internal/store` |
| PSP client with error classification (declined / not sent / unknown) | `internal/psp` |
| Unknown-outcome handling (inquiry worker, no blind retries) | `internal/psp`, `internal/payment` |
| Webhook verification, dedupe, out-of-order handling | `internal/webhook` |
| Transactional outbox | `internal/outbox` |
| TCC fund reservation on wallets | `internal/wallet` |
| Saga with compensation (off-ramp payout) | `internal/saga` |
| Payment routing with health-based failover | `internal/routing` |
| Reconciliation and settlement reporting | `internal/recon` |

A fake PSP (`cmd/fakepsp`) injects timeouts, 500s after charging, and
duplicate, delayed or reordered webhooks, so every concept is tested against
the failure it exists to handle.

## Design rules

- Amounts are `int64` minor units with a currency. No floats, anywhere.
- A timeout is not a failure: unknown outcomes are verified with the PSP, never blindly retried or failed over.
- Every state change goes through the state machine.
- Core packages are hand-written. The fake PSP, infra config and demo scripts are AI-assisted and reviewed.

## Run

```
make check   # go vet + go test -race
```

## Roadmap

| Milestone | Scope | Target |
| --- | --- | --- |
| M1 | Money, state machine, idempotency, Postgres + optimistic locking | 2026-12-09 |
| M2 | Fake PSP, PSP client, unknown outcomes, webhooks | 2026-12-19 |
| M3 | Transactional outbox, TCC wallet holds, saga compensation | 2026-12-31 |
| M4 | Routing, reconciliation, settlement reports | 2027-01-08 |
| M5 | End-to-end fault-injection demo, write-up | 2027-01-13 |

## License

MIT
