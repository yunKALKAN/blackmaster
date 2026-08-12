# MIOS Release Notes

## Version 0.7.0 — feature/runtime-hardening

### Implemented

- Real Solana Devnet `SystemProgram.Transfer` via `solana-go`.
- `getTransaction` independent on-chain verification (source, destination, amount, fee, `meta.err`).
- Treasury balance and authorization checks before broadcast.
- Hardened signer: `SOLANA_PRIVATE_KEY` or `SOLANA_KEYPAIR`, no panic, no fallback.
- CFEL, Receipt and Audit bind verified execution evidence.
- `mios version` / `--version` commands.
- Receipt `SUCCESS` requires `VERIFIED` status and real on-chain evidence.

### CI

- `test.yml`: gofmt, vet, test, race, coverage.
- `build.yml`: Linux/amd64 and Windows binaries.
- `security.yml`: Gitleaks, govulncheck, gosec high-severity.
- `devnet.yml`: manually gated live Devnet acceptance.

### Blockers

- Real Devnet E2E not executed because credentials are not present in the environment.
- Historical `receiver.json` secret in commit `5007e53`; key rotation recommended.

### Status

- `PRODUCTION READY = FALSE`
- `MAINNET = LOCKED`
