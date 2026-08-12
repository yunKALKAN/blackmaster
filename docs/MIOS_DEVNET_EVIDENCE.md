# MIOS Real Devnet Evidence

> This artifact contains only public, on-chain evidence from a real Solana Devnet withdrawal executed by the MIOS CLI. No private keys or seed phrases are included.

## Network

- **Network:** `devnet`
- **RPC Endpoint:** `https://api.devnet.solana.com`

## Transaction 1 — `payment execute --broadcast`

| Field | Value |
|---|---|
| Signature / TxID | `bTeMgRYJLRDjubpCLcTdpzPvKG5Jo6oALkTfZE76PMDYzG9NLSiHiU5Hq32xLFbgcEkYpGa6JFeQqM4q4hqYZJJ` |
| Slot | `483072932` |
| Confirmation | `finalized` |
| `meta.err` | `null` |
| Fee | `0.000005000 SOL` (5000 lamports) |
| Source | `BDYonxiQxZ7vy55FEHHQg9TtwrHViF7WXiZm7P8t9y5F` |
| Destination | `4Nke7gCmKW2FTwkRMoFKLeQvbMDhRqVHCNv8qgZ4HV82` |
| Amount | `0.001000000 SOL` (1000000 lamports) |
| Program | `11111111111111111111111111111111` (System Program) |
| Instruction | `transfer` |
| CFEL ID | `CFEL-bTeMgRYJ` |
| Explorer | `https://explorer.solana.com/tx/bTeMgRYJLRDjubpCLcTdpzPvKG5Jo6oALkTfZE76PMDYzG9NLSiHiU5Hq32xLFbgcEkYpGa6JFeQqM4q4hqYZJJ?cluster=devnet` |

## Transaction 2 — `payment receipt`

| Field | Value |
|---|---|
| Signature / TxID | `5bugufHBduk7aSbz9DeKyYe7MYGSBbGqTg3SLVrYx9Du2qGtiWqbSp8hg3yfj5uxBvNvzJf1Yfv64xfuimTkL97k` |
| Slot | `483072985` |
| Confirmation | `finalized` |
| `meta.err` | `null` |
| Fee | `0.000005000 SOL` (5000 lamports) |
| Source | `BDYonxiQxZ7vy55FEHHQg9TtwrHViF7WXiZm7P8t9y5F` |
| Destination | `4Nke7gCmKW2FTwkRMoFKLeQvbMDhRqVHCNv8qgZ4HV82` |
| Amount | `0.001000000 SOL` (1000000 lamports) |
| Receipt ID | `RCPT-000001` |
| CFEL ID | `CFEL-5bugufHB` |
| Audit ID | `AUDIT-1786501751052626300` |
| Explorer | `https://explorer.solana.com/tx/5bugufHBduk7aSbz9DeKyYe7MYGSBbGqTg3SLVrYx9Du2qGtiWqbSp8hg3yfj5uxBvNvzJf1Yfv64xfuimTkL97k?cluster=devnet` |

## Verification Result

- `getSignatureStatuses` returned `finalized`.
- `getTransaction` returned `meta.err == null`.
- On-chain transfer instruction matched the configured source, destination and lamport amount.
- Source public key equals the configured treasury/signer.
- Destination public key equals the configured `SOLANA_DESTINATION`.
- CFEL, Receipt and Audit were generated from verified execution.

## Status

- `MIOS DEVNET E2E = PASS`
- `PRODUCTION READY = FALSE` (still awaiting mainnet readiness review)
- `MAINNET = LOCKED`
