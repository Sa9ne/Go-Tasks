# Money Transfer System

A small Go project I made to practice concurrency and working with transactions.

## Versions

- **v1** — Basic user structure, deposits and withdrawals.
- **v2** — Added transactions and a payment system.
- **v3** — Added concurrent transaction processing using goroutines and channels.
- **v4** — Added mutexes to prevent data races.

## How to run

```bash
git switch v4
cd Money_System
go run .
```

To check for data races:

```bash
go run -race ./...
```