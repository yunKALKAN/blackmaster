# MIOS Devnet Acceptance

## Goal

Verify the end-to-end real Solana Devnet withdrawal path using the MIOS CLI.

## Prerequisites

- `SOLANA_PRIVATE_KEY` or `SOLANA_KEYPAIR`
- `SOLANA_DESTINATION` (different from treasury)
- `SOLANA_AMOUNT` (small, e.g. `0.001`)
- Devnet RPC: `https://api.devnet.solana.com`

## Procedure

```powershell
$env:SOLANA_PRIVATE_KEY = "<base58-treasury-private-key>"
$env:SOLANA_DESTINATION = "<recipient-public-key>"
$env:SOLANA_AMOUNT = "0.001"

.\dist\mios.exe payment build
.\dist\mios.exe payment propose
.\dist\mios.exe payment execute --broadcast
.\dist\mios.exe payment receipt
```

## Verification steps

The production path performs the following automatically:

1. `getLatestBlockhash`
2. Build `SystemProgram.Transfer`
3. Sign with Ed25519
4. `sendTransaction`
5. Poll `getSignatureStatuses` until `finalized`
6. Call `getTransaction` and verify:
   - `meta.err == null`
   - source == treasury
   - destination == `SOLANA_DESTINATION`
   - lamports == requested amount
7. Generate CFEL, Receipt and Audit

## Evidence

After a successful run the CLI reports:

- Network
- Signature
- Slot
- Confirmation status
- `meta.err`
- Fee
- Destination
- Amount
- CFEL ID
- Receipt ID
- Audit ID
- Explorer URL

## Failure handling

If any step fails the CLI exits with a non-zero code and `PRODUCTION READY` remains `FALSE`.
