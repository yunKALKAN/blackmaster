# MIOS Withdrawal Architecture

## Layers

| Layer | Components |
|---|---|
| L5 CLI | `cmd/mios/main.go`, `internal/cli/payment/*`, `internal/cli/receipt/*` |
| L4 Business | `internal/payment`, `internal/proposal`, `internal/receipt` |
| L3 Executor | `internal/executor`, `src/squads/cfel_writer.go` |
| L2 Blockchain | `internal/blockchain` (RPC, Signer) |
| L1 Infrastructure | `internal/treasury` (public key/balance/authorization) |

## Authoritative live path

```text
CLI payment execute --broadcast
  → PaymentPlan
  → Proposal
  → Payment.ExecuteService
  → Executor.Execute
  → BlockchainAdapter.ExecuteTransfer
  → RPCClient (getLatestBlockhash, sendTransaction, getSignatureStatuses, getTransaction)
  → CFELWriter
  → ReportGenerator
  → ReceiptBuilder
  → AuditLedger
```

## Squads

`src/squads` is currently **NOT IMPLEMENTED / DESIGN ONLY** for production withdrawal. It is not part of the live Solana direct transfer path.
