#!/usr/bin/env python3
"""Helm yokken Chart iskelet + values referans doğrulaması (COMMIT-0023)."""
from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def main() -> int:
    required = [
        ROOT / "Chart.yaml",
        ROOT / "values.yaml",
        ROOT / "templates" / "_helpers.tpl",
        ROOT / "templates" / "virtualservice.yaml",
    ]
    for p in required:
        if not p.is_file():
            print(f"FAIL: eksik dosya {p}")
            return 1

    chart = (ROOT / "Chart.yaml").read_text(encoding="utf-8")
    if "name: blackmaster-backbone" not in chart:
        print("FAIL: Chart.yaml name")
        return 1
    if "version: 0.1.0" not in chart:
        print("FAIL: Chart.yaml version")
        return 1

    values = (ROOT / "values.yaml").read_text(encoding="utf-8")
    for key in (
        "domain: mucize.io",
        "msp001.mucize.io",
        "blackmaster.mucize.io",
        "retryAttempts: 3",
        "timeout: 15s",
    ):
        if key not in values:
            print(f"FAIL: values eksik: {key}")
            return 1

    vs = (ROOT / "templates" / "virtualservice.yaml").read_text(encoding="utf-8")
    for needle in (
        "kind: VirtualService",
        "blackmaster-backbone.name",
        "blackmaster.routing.sniHosts",
        "msp001.routing.sniHosts",
        "blackmaster-service",
        "msp001-gatekeeper",
    ):
        if needle not in vs:
            print(f"FAIL: virtualservice eksik: {needle}")
            return 1

    helpers = (ROOT / "templates" / "_helpers.tpl").read_text(encoding="utf-8")
    if "blackmaster-backbone.name" not in helpers:
        print("FAIL: helpers define")
        return 1

    print("PASS: blackmaster-backbone chart iskelet + values referans dogrulandi")
    print("NOT: helm template dry-run icin Helm CLI gerekli (bu ortamda yoksa yukleyin)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
