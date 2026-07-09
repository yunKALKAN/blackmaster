#!/usr/bin/env python3
"""Go kaynaklarinda UTF-8/UTF-16 BOM arar; bulursa exit 1 (CI gate)."""
from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
UTF8_BOM = b"\xef\xbb\xbf"
UTF16_LE = b"\xff\xfe"
UTF16_BE = b"\xfe\xff"
SKIP_DIRS = {".git", "vendor", "node_modules", "dist", ".venv", "venv"}


def iter_go_files(root: Path):
    for p in root.rglob("*.go"):
        if any(part in SKIP_DIRS for part in p.parts):
            continue
        yield p


def main() -> int:
    bad: list[str] = []
    for path in iter_go_files(ROOT):
        data = path.read_bytes()
        if not data:
            continue
        if data.startswith(UTF16_LE) or data.startswith(UTF16_BE):
            bad.append(f"UTF-16 BOM: {path.relative_to(ROOT)}")
            continue
        if UTF8_BOM in data:
            idx = data.find(UTF8_BOM)
            where = "baslangic" if idx == 0 else f"offset={idx}"
            bad.append(f"UTF-8 BOM ({where}): {path.relative_to(ROOT)}")
    if bad:
        print("HATA: Go dosyalarinda BOM bulundu (Go: invalid BOM in the middle of the file):")
        for line in bad:
            print(f"  - {line}")
        print("Duzelt: python scripts/strip_bom.py")
        return 1
    print("OK: BOM yok")
    return 0


if __name__ == "__main__":
    sys.exit(main())
