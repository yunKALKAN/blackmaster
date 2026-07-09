# BLACKMASTER Security Automation — ULTRA MASTER XVIII PHASE 64

## Amaç

Repository güvenliğini sürekli kontrol etmek.

## Bileşenler

```text
security/
├── dependency-scan      → govulncheck
├── secret-detection     → gitleaks
├── vulnerability-check  → gosec
├── container-scan       → (XIX: image scan)
└── compliance-report    → CI gate özeti
```

## Katman modeli

```text
Commit
  → Security Scan
  → Risk Detection
  → Approval Gate
  → Production Eligibility
```

## ASLA commit edilmez

- `.env` / `.env.*`
- private key / seed / wallet secret
- API credential

Sadece public address, kaynak, test, dokümantasyon.

## Politika dosyaları

- `security/gitleaks.toml` — secret detection kuralları
- `security/gosec.json` — (opsiyonel) severity ayarı

## Blockchain / Treasury

Kritik işlemler:

- Multi-Sig
- 2-Stage Approval
- MEV Guard / private routing
- Private RPC
- Immutable Logging (CFEL)
