#!/usr/bin/env python3
"""COMMIT-0023 Helm packaging iskelet doğrulaması."""
from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def must_exist(rel: str) -> None:
    p = ROOT / rel
    if not p.is_file() and not p.is_dir():
        raise SystemExit(f"FAIL: eksik {rel}")


def must_contain(rel: str, *needles: str) -> None:
    text = (ROOT / rel).read_text(encoding="utf-8")
    for n in needles:
        if n not in text:
            raise SystemExit(f"FAIL: {rel} icinde yok: {n}")


def main() -> int:
    for rel in (
        "values.yaml",
        "blackmaster/Chart.yaml",
        "blackmaster/templates/deployment.yaml",
        "blackmaster/templates/service.yaml",
        "msp001/Chart.yaml",
        "msp001/templates/deployment.yaml",
        "msp001/templates/service.yaml",
        "gateway/Chart.yaml",
        "gateway/templates/gateway.yaml",
        "gateway/templates/virtualservice.yaml",
    ):
        must_exist(rel)

    must_contain(
        "values.yaml",
        "image:",
        "probes:",
        "resources:",
        "existingSecret",
        "msp001.mucize.io",
        "blackmaster.mucize.io",
    )
    must_contain(
        "blackmaster/templates/deployment.yaml",
        "livenessProbe",
        "readinessProbe",
        "resources:",
        "RollingUpdate",
    )
    must_contain(
        "msp001/templates/deployment.yaml",
        "livenessProbe",
        "msp001-gatekeeper",
    )
    must_contain(
        "gateway/templates/virtualservice.yaml",
        "sniHosts",
        "blackmaster.serviceHost",
        "msp001.serviceHost",
        "retryAttempts",
    )
    must_contain(
        "gateway/values.yaml",
        "blackmaster-service",
        "msp001-gatekeeper",
    )
    must_contain("gateway/templates/gateway.yaml", "PASSTHROUGH")

    print("PASS: deploy/helm packaging (blackmaster + msp001 + gateway)")
    print("SNI routing + probes + resources + secret ref + rollback strategy ready")
    return 0


if __name__ == "__main__":
    sys.exit(main())
