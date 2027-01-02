# Money Transfer System

A small Go project to practice transactions and concurrent programming.

## Versions

- v1 — Users, deposits and withdrawals.
- v2 — Payment system and transactions.
- v3 — Goroutines, channels and worker pool.
- v4 — Mutexes to protect user balances.

## How to run

Select the branch you want to test:

```bash
git switch v4
cd Money_System
go run .
```

Check for data races:

```bash
go run -race ./...
```

Version v3 may contain data races, which are fixed in v4.