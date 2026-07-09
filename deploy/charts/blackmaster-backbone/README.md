# blackmaster-backbone (Helm Chart)

**COMMIT-0023 / YET-0027** — Helm tabanlı deklaratif dağıtım (Seviye 1).

## Paket

| Kaynak | Açıklama |
|--------|----------|
| `Chart.yaml` | Chart meta (v0.1.0 / app 1.1.0) |
| `values.yaml` | SNI hostları, MSP-001, gateway |
| `templates/virtualservice.yaml` | Istio VirtualService (SNI TLS) |

## Kurulum

```bash
# Dry-run (sözdizimi + değer eşleşmesi)
helm template blackmaster-backbone ./deploy/charts/blackmaster-backbone/ --debug

# Küme
helm upgrade --install blackmaster-backbone ./deploy/charts/blackmaster-backbone/ \
  -n blackmaster --create-namespace
```

## values özeti

- `global.domain`: mucize.io
- `blackmaster.routing.sniHosts`: blackmaster / api
- `msp001.routing.sniHosts`: msp001 / gatekeeper
