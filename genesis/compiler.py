from pathlib import Path
from datetime import datetime
import sys


class GenesisCompiler:

    VERSION = "Genesis v1.1"

    def __init__(self):
        self.root = Path(__file__).resolve().parent.parent

    def run(self):
        self.banner()
        self.environment()
        self.create_structure()
        self.create_files()
        self.finish()

    def banner(self):
        print("=" * 60)
        print("BLACKMASTER GENESIS COMPILER")
        print("=" * 60)
        print()

    def environment(self):
        print("[1/4] Environment Check")
        print(f"Python : {sys.version.split()[0]}")
        print(f"Root   : {self.root}")
        print(f"Time   : {datetime.now()}")
        print("Status : OK")
        print()

    def create_structure(self):
        print("[2/4] Creating structure...")

        folders = [
            "kernel",
            "foundation",
            "constitution",
            "deployment",
            "runtime",
            "agents",
            "plugins",
            "configs",
            "docs",
            "tests",
            "scripts",
            "docker",
            "logs",
            "artifacts",
            "dna",
            "generated",
        ]

        for folder in folders:
            p = self.root / folder
            p.mkdir(parents=True, exist_ok=True)
            print("✓", folder)

        print()

    def create_files(self):

        print("[3/4] Creating default files...")

        files = {
            "docs/README.md": "# MIOS\n",
            "constitution/constitution.yaml": "# Constitution\n",
            "foundation/foundation.yaml": "# Foundation\n",
            "deployment/deployment.yaml": "# Deployment\n",
            "configs/mios.yaml": "# Config\n",
            "artifacts/build_manifest.json": "{}\n",
            "runtime/runtime_manifest.json": "{}\n",
        }

        for name, content in files.items():
            path = self.root / name

            if not path.exists():
                path.write_text(content, encoding="utf-8")

            print("✓", name)

        print()

    def finish(self):
        print("[4/4] Genesis Complete")
        print()
        print("SYSTEM STATUS : OPERATIONAL")