#!/usr/bin/env python3
"""Check generator reproducibility, manifest consistency, and localhost-only contract."""
from pathlib import Path
import hashlib, json, tempfile, subprocess, sys
ROOT=Path(__file__).resolve().parents[1]
def digest(p): return hashlib.sha256(p.read_bytes()).hexdigest()
def run(out): subprocess.run([sys.executable,str(ROOT/'world/generate.py'),'--output',str(out),'--seed','20261223'],check=True,capture_output=True,text=True)
def main():
    with tempfile.TemporaryDirectory() as tmp:
        a=Path(tmp)/'a'; b=Path(tmp)/'b'; run(a); run(b)
        ma=json.loads((a/'SHA256SUMS.json').read_text()); mb=json.loads((b/'SHA256SUMS.json').read_text())
        if ma!=mb: print('FAIL generated manifests differ for identical seed'); return 1
        for rel,expected in ma['files'].items():
            if digest(a/rel)!=expected: print(f'FAIL hash mismatch: {rel}'); return 1
        defects=json.loads((a/'defects.json').read_text())['defects']
        if len(defects)<12: print(f'FAIL expected >=12 documented defects, found {len(defects)}'); return 1
    api=(ROOT/'world/mock_api.py').read_text()
    if "HTTPServer(('127.0.0.1',args.port)" not in api: print('FAIL API server must bind loopback'); return 1
    print(f'World check passed: deterministic hashes, {len(defects)} documented defects, localhost binding')
    return 0
if __name__=='__main__': sys.exit(main())
