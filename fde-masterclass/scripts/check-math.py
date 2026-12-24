#!/usr/bin/env python3
"""Recompute declared calculation JSON values and check numeric prose references.
Calculation files use: {id, inputs:{...}, formula, expected}. Supported formulae: sum, product, ratio, percent.
"""
from pathlib import Path
import json, math, re, sys
ROOT=Path(__file__).resolve().parents[1]
OPS={'sum':lambda x:sum(x),'product':lambda x:math.prod(x),'ratio':lambda x:x[0]/x[1],'percent':lambda x:100*x[0]/x[1]}
def main():
    errors=[]; count=0
    for path in sorted((ROOT/'calc').rglob('*.json')):
        data=json.loads(path.read_text(encoding='utf-8')); count+=1
        values=list(data['inputs'].values()); result=OPS[data['formula']](values)
        if not math.isclose(result,float(data['expected']),rel_tol=1e-9,abs_tol=1e-9):
            errors.append(f'{path.relative_to(ROOT)}: expected {data["expected"]}, recomputed {result}')
        # A calculation record may contain multiple outputs, each tied to prose.
        for check in data.get('prose_checks', []):
            prose=(ROOT/check['file']).read_text(encoding='utf-8')
            if str(check['value']) not in prose:
                errors.append(f'{path.relative_to(ROOT)}: prose value {check["value"]} absent from {check["file"]}')
        if data.get('prose_file') and data.get('prose_value'):
            prose=(ROOT/data['prose_file']).read_text(encoding='utf-8')
            if str(data['prose_value']) not in prose:
                errors.append(f'{path.relative_to(ROOT)}: prose value {data["prose_value"]} absent from {data["prose_file"]}')
    if errors: print('\n'.join('FAIL '+e for e in errors)); return 1
    print(f'Math check passed: {count} calculation files recomputed')
    return 0
if __name__=='__main__': sys.exit(main())
