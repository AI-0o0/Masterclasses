"""Small deterministic evaluation harness; stub results are not model evidence."""
import json
import sys
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path: sys.path.insert(0,str(ROOT))
from world.llm_client import StubLLMClient

CASES=ROOT/"labs/ch22-evaluation/golden.json"

def evaluate(cases_path=CASES):
    cases=json.loads(Path(cases_path).read_text(encoding="utf-8")); client=StubLLMClient(); rows=[]
    if not isinstance(cases, list) or not cases or len({c['id'] for c in cases}) != len(cases):
        raise ValueError('expected a nonempty set of unique cases')
    for c in cases:
        output=client.complete(c["prompt"],purpose=c["purpose"])
        task=output==c["expected"]
        retrieval=(c["retrieved"]==c["expected_source"])
        rows.append({"id":c["id"],"task_pass":task,"retrieval_pass":retrieval})
    return {"n":len(rows),"task_passes":sum(x["task_pass"] for x in rows),"retrieval_passes":sum(x["retrieval_pass"] for x in rows),"rows":rows}

def main():
    r=evaluate(sys.argv[1] if len(sys.argv)>1 else CASES); print(f"Evaluation: cases={r['n']} task_pass={r['task_passes']}/{r['n']} retrieval_pass={r['retrieval_passes']}/{r['n']}")
    print("Evidence: deterministic stub mechanics only; no real-model quality claim")
    failures = [row['id'] for row in r['rows'] if not (row['task_pass'] and row['retrieval_pass'])]
    print('Regression gate: ' + ('FAIL' if failures else 'PASS'))
    if failures:
        raise SystemExit('Failed cases: ' + ', '.join(failures))
if __name__=="__main__": main()
