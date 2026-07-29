# MIOS Helm Packaging — COMMIT-0023 / YET-0027

```text
deploy/helm/
├── values.yaml          # ortak (env / image / probe / resource)
├── blackmaster/         # Runtime Deployment + Service
├── msp001/              # Gatekeeper Deployment + Service
├── gateway/             # Istio Gateway + SNI VirtualService
└── charts/              # (opsiyonel alt paketler)
```

Bağlı chart (önceki): `deploy/charts/blackmaster-backbone/` — VS iskeleti.

## COMMIT-0022 (ACTIVE)

SNI → Dynamic Mapping → Routing Policy → MSP-001 / BLACKMASTER

## Kurulum (rollback destekli)

```bash
# Dry-run
helm template bm ./deploy/helm/blackmaster -f ./deploy/helm/values.yaml
helm template msp ./deploy/helm/msp001 -f ./deploy/helm/values.yaml
helm template gw ./deploy/helm/gateway -f ./deploy/helm/values.yaml

# Install
helm upgrade --install blackmaster ./deploy/helm/blackmaster \
  -f ./deploy/helm/values.yaml -n blackmaster --create-namespace \
  --atomic --timeout 5m

helm upgrade --install msp001 ./deploy/helm/msp001 \
  -f ./deploy/helm/values.yaml -n blackmaster --atomic

helm upgrade --install gateway ./deploy/helm/gateway \
  -f ./deploy/helm/values.yaml -n blackmaster --atomic

# Rollback
helm rollback blackmaster 0 -n blackmaster
```

## Kontrol noktaları

| Konu | Nerede |
|------|--------|
| Image tag | `values.yaml` → `*.image.tag` |
| Environment | `global.environment` + `env[]` |
| Secret | `existingSecret` (cluster secret; chart secret yazmaz) |
| Health probe | `probes.liveness/readiness` |
| Resource limit | `resources.requests/limits` |
| Rollback | `--atomic` + `helm rollback` |

## Doğrulama (Helm CLI yoksa)

```bash
python deploy/helm/tests/validate_packaging.py
```
