# MIOS Production Runbook

## Scope

This runbook covers the real Solana Devnet withdrawal path for MIOS v0.7.0.
Mainnet is intentionally **LOCKED** until every production gate is satisfied.

## Architecture

```text
Payment
  → PaymentPlan
  → Proposal
  → Treasury/Authorization
  → Executor
  → BlockchainAdapter
  → Solana RPC
  → Signature
  → Finalized
  → getTransaction + meta.err == null
  → CFEL
  → Receipt
  → Audit
```

## Environment variables

| Variable | Purpose | Required for live broadcast |
|---|---|---|
| `SOLANA_PRIVATE_KEY` | Base58 encoded treasury private key | Yes |
| `SOLANA_KEYPAIR` | Path to keypair JSON file | Alternative |
| `SOLANA_DESTINATION` | Recipient public key | Yes |
| `SOLANA_AMOUNT` | Amount in SOL | Yes |
| `MIOS_DEMO` | Set `1` for dry-run without credentials | No |

## CLI commands

```text
mios version
mios payment build
mios payment propose
mios payment execute
mios payment execute --broadcast
mios payment verify <signature>
mios payment receipt
```

## Live withdrawal

1. Set `SOLANA_PRIVATE_KEY`, `SOLANA_DESTINATION`, `SOLANA_AMOUNT`.
2. Run `mios payment build` to create a `PaymentPlan`.
3. Run `mios payment propose` to create a `Proposal`.
4. Run `mios payment execute --broadcast` to build, sign, broadcast and verify.
5. Run `mios payment receipt` to generate CFEL, Receipt and Audit.

## Acceptance criteria

A transaction is considered successful only when:

- `VerificationStatus == "VERIFIED"`
- `Signature != ""`
- `TxID != ""`
- `Slot > 0`
- `CFELID != ""`
- `getSignatureStatuses` returns `finalized`
- `getTransaction` succeeds and `meta.err == null`
- On-chain `destination` matches `Proposal.Destination`
- On-chain `lamports` matches `Proposal.Amount`

## Security

- Never log or print `SOLANA_PRIVATE_KEY`.
- `receiver.json` and similar key material are `.gitignore`d and must not be committed.
- Mainnet remains locked.
