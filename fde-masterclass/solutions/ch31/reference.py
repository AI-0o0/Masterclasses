"""Chapter 31: Case Study: Restricted-Network Bank-Like Deployment. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch31-restricted"

from hashlib import sha256
from tempfile import TemporaryDirectory


def decide(bundle, authenticated, groups, smoke=True):
    manifest = {"app": "v1", "rules": "reader"}
    if bundle.keys() != manifest.keys():
        return "reject-inventory"
    with TemporaryDirectory(dir=LAB) as directory:
        for name, value in manifest.items():
            dest = Path(directory) / name
            dest.write_bytes(bundle[name].encode())
            if sha256(dest.read_bytes()).digest() != sha256(value.encode()).digest():
                return "reject-content"
    if authenticated is not True or "granite-readers" not in groups:
        return "deny"
    return "read-only" if smoke is True else "restore"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
