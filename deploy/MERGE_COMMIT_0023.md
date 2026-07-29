# MERGE KAYDI — COMMIT-0023

```text
COMMIT-0023
YET-0027
Helm Chart Tamamlama / Deklaratif Dağıtım
Durum: IMPLEMENT → ACTIVE aday
```

## Kapsam

```text
deploy/helm/
├── values.yaml
├── blackmaster/   # image, probe, resource, secret ref
├── msp001/
└── gateway/       # SNI Gateway + VirtualService
```

Ayrıca: `deploy/charts/blackmaster-backbone/` (önceki VS chart).

## Kontrol noktaları

- [x] image tag yönetimi (`*.image.tag`)
- [x] environment ayrımı (`global.environment` / env)
- [x] secret/config ayrımı (`existingSecret`, chart secret yazmaz)
- [x] health probe (liveness/readiness)
- [x] resource limit
- [x] rollback (`--atomic`, RollingUpdate maxUnavailable: 0)

## Doğrulama

```bash
python deploy/helm/tests/validate_packaging.py
# helm template ...  (CLI varsa)
```
