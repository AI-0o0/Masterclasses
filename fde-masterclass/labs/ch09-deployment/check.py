import hashlib
import json
import re
import sys
from pathlib import Path


def check(path: Path) -> list[str]:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return ["invalid JSON manifest"]
    if not isinstance(data, dict):
        return ['expected a manifest object']
    errors = []
    for key in ("version", "runtime", "files", "secret_policy", "verification"):
        if not data.get(key): errors.append(f"missing {key}")
    if data.get("offline") is not True: errors.append("offline must be true")
    if "secret" not in str(data.get("secret_policy", "")).lower() or "value" not in str(data.get("secret_policy", "")).lower():
        errors.append("secret policy must forbid values")
    if not isinstance(data.get("files"), list) or not data["files"]:
        errors.append("files must be a non-empty list")
    else:
        base = path.resolve().parent
        seen = set()
        for item in data["files"]:
            name = item.get('path') if isinstance(item, dict) else None
            if not isinstance(name, str) or not name or '\x00' in name:
                errors.append('missing file path')
                continue
            if any(part in name.lower() for part in ('.key', 'password', '.env', '.pem')):
                errors.append('secret-like file in bundle')
                continue
            if not re.fullmatch(r'[0-9a-f]{64}', str(item.get('sha256',''))):
                errors.append("each file needs a relative path and 64-character SHA-256")
                continue
            if ':' in name or '\\' in name or Path(name).is_absolute() or '..' in Path(name).parts:
                errors.append('use relative paths inside the bundle')
                continue
            candidate = (base / name).resolve()
            if not candidate.is_relative_to(base) or candidate in seen or not candidate.is_file():
                errors.append('missing, duplicate or out-of-bundle file')
                continue
            seen.add(candidate)
            if hashlib.sha256(candidate.read_bytes()).hexdigest() != item['sha256']:
                errors.append('file content differs from manifest')
    return errors


if __name__ == "__main__":
    if len(sys.argv) != 2: raise SystemExit("Usage: python check.py <manifest.json>")
    errors = check(Path(sys.argv[1]))
    if errors:
        print("Deployment manifest check failed:\n" + "\n".join("- " + e for e in errors)); raise SystemExit(1)
    print("Deployment manifest check passed: required fields, listed paths and file hashes checked")
