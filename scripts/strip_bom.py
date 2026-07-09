#!/usr/bin/env python3
"""Tum .go dosyalarindan UTF-8/UTF-16 BOM temizler; UTF-8 (BOM'suz) yazar."""
from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
UTF8_BOM = b"\xef\xbb\xbf"
UTF16_LE = b"\xff\xfe"
UTF16_BE = b"\xfe\xff"
SKIP_DIRS = {".git", "vendor", "node_modules", "dist", ".venv", "venv"}


def clean_bytes(data: bytes) -> tuple[bytes, bool]:
    changed = False
    if data.startswith(UTF16_LE):
        text = data[2:].decode("utf-16-le")
        text = text.replace("\ufeff", "")
        text = text.replace("\r\n", "\n").replace("\r", "\n")
        return text.encode("utf-8"), True
    if data.startswith(UTF16_BE):
        text = data[2:].decode("utf-16-be")
        text = text.replace("\ufeff", "")
        text = text.replace("\r\n", "\n").replace("\r", "\n")
        return text.encode("utf-8"), True

    if UTF8_BOM in data or b"\x00" not in data[: min(4, len(data))]:
        text = data.decode("utf-8", errors="surrogateescape")
        if "\ufeff" in text or data.startswith(UTF8_BOM):
            text = text.replace("\ufeff", "")
            # normalize newlines lightly only if we already change
            text = text.replace("\r\n", "\n").replace("\r", "\n")
            out = text.encode("utf-8")
            return out, out != data
    return data, changed


def main() -> int:
    fixed = 0
    for path in ROOT.rglob("*.go"):
        if any(part in SKIP_DIRS for part in path.parts):
            continue
        raw = path.read_bytes()
        if not raw:
            continue
        out, changed = clean_bytes(raw)
        if not changed and UTF8_BOM in raw:
            out = raw.replace(UTF8_BOM, b"")
            changed = True
        if changed:
            path.write_bytes(out)
            fixed += 1
            print(f"FIXED: {path.relative_to(ROOT)}")
    print(f"done fixed={fixed}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
