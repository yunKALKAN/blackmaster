# MIOS Security

## Secret handling

- `SOLANA_PRIVATE_KEY` or `SOLANA_KEYPAIR` are the only supported signer sources.
- No fallback to `~/.config/solana/id.json`.
- Private key bytes are never logged, printed, or written to CFEL/Receipt/Audit.
- `receiver.json` is no longer tracked and is `.gitignore`d.

## Historical secret

`receiver.json` was present in commit `5007e53` (initial architecture). It has been removed from the index. **Key rotation is recommended** before any mainnet consideration.

## Validation

- Destination must be a valid Solana public key.
- Self-transfer is rejected.
- Amount must be positive, finite and not NaN.
- Treasury balance must cover amount + fee + reserve before broadcast.
- Network must match.

## CI security

- Gitleaks secret scanning
- govulncheck vulnerability scanning
- `gosec` high-severity findings break the build (no `|| true`)

## Mainnet

**Mainnet is LOCKED.** Only Devnet live execution is authorized.
