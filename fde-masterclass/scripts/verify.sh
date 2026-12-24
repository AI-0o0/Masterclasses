#!/usr/bin/env bash
set -eu
if ! command -v python >/dev/null 2>&1; then
    command -v python3 >/dev/null 2>&1 || { echo 'Install Python 3 first.' >&2; exit 1; }
    python() { python3 "$@"; }
    export -f python
fi
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
python "$ROOT/world/generate.py" --output "$ROOT/world/generated" --seed 20261223
python "$ROOT/scripts/check-world.py"
python "$ROOT/world/test_mock_api.py"
python -m unittest discover -s "$ROOT" -p 'test_*.py' -v
python "$ROOT/scripts/check-math.py"
python "$ROOT/scripts/check-artifacts.py"
bash "$ROOT/scripts/check-links.sh"
bash "$ROOT/scripts/check-structure.sh"
bash "$ROOT/scripts/check-diagrams.sh"
python "$ROOT/scripts/check-placeholders.py"
python "$ROOT/scripts/check-completion.py"
python "$ROOT/labs/ch00-role-charter/check.py" "$ROOT/solutions/ch00/project/role-charter.md"
python -m unittest discover -s "$ROOT/labs/ch00-role-charter/tests" -v
python "$ROOT/labs/ch01-discovery/check.py" "$ROOT/solutions/ch01/project"
python -m unittest discover -s "$ROOT/labs/ch01-discovery/tests" -v
python "$ROOT/labs/ch02-stakeholders/check.py" "$ROOT/solutions/ch02/project"
python -m unittest discover -s "$ROOT/labs/ch02-stakeholders/tests" -v
python "$ROOT/labs/ch03-scoping/check.py" "$ROOT/solutions/ch03/project"
python -m unittest discover -s "$ROOT/labs/ch03-scoping/tests" -v
python "$ROOT/labs/ch04-communication/check.py" "$ROOT/solutions/ch04"
python -m unittest discover -s "$ROOT/labs/ch04-communication/tests" -v
python "$ROOT/labs/ch05-engagement/check.py" "$ROOT/solutions/ch05/project/gates.json"
python -m unittest discover -s "$ROOT/labs/ch05-engagement/tests" -v
python -m unittest discover -s "$ROOT/labs/ch06-backend/tests" -v
python "$ROOT/labs/ch07-sql/check.py"
python -m unittest discover -s "$ROOT/labs/ch07-sql/tests" -v
python "$ROOT/labs/ch08-debugging/check.py" "$ROOT/solutions/ch08/repro.md"
python -m unittest discover -s "$ROOT/labs/ch08-debugging/tests" -v
python "$ROOT/labs/ch09-deployment/check.py" "$ROOT/solutions/ch09/bundle-manifest.json"
python -m unittest discover -s "$ROOT/labs/ch09-deployment/tests" -v
python "$ROOT/labs/ch10-identity/check.py" "$ROOT/solutions/ch10"
python -m unittest discover -s "$ROOT/labs/ch10-identity/tests" -v
python "$ROOT/labs/ch11-reliability/check.py" "$ROOT/solutions/ch11"
python -m unittest discover -s "$ROOT/labs/ch11-reliability/tests" -v
python "$ROOT/labs/ch12-integration/receiver.py"
python -m unittest discover -s "$ROOT/labs/ch12-integration/tests" -v
python "$ROOT/labs/ch12-integration/check.py" "$ROOT/solutions/ch12"
python "$ROOT/labs/ch13-dirty-data/detector.py" --output "$ROOT/solutions/ch13/quality_report.json"
python "$ROOT/labs/ch13-dirty-data/check.py" "$ROOT/solutions/ch13/quality_report.json"
python -m unittest discover -s "$ROOT/labs/ch13-dirty-data/tests" -v
python "$ROOT/labs/ch14-entity-resolution/evaluator.py"
python -m unittest discover -s "$ROOT/labs/ch14-entity-resolution/tests" -v
python "$ROOT/labs/ch14-entity-resolution/check.py" "$ROOT/solutions/ch14"
python "$ROOT/labs/ch15-pipelines/pipeline.py"
python -m unittest discover -s "$ROOT/labs/ch15-pipelines/tests" -v
python "$ROOT/labs/ch15-pipelines/check.py" "$ROOT/solutions/ch15"
python "$ROOT/labs/ch16-legacy/layout_check.py"
python -m unittest discover -s "$ROOT/labs/ch16-legacy/tests" -v
python "$ROOT/labs/ch16-legacy/check.py" "$ROOT/solutions/ch16"
python "$ROOT/labs/ch17-quality/evaluator.py"
python -m unittest discover -s "$ROOT/labs/ch17-quality/tests" -v
python "$ROOT/labs/ch17-quality/check.py" "$ROOT/solutions/ch17"
python "$ROOT/labs/ch18-llm-fundamentals/cost.py"
python -m unittest discover -s "$ROOT/labs/ch18-llm-fundamentals/tests" -v
python "$ROOT/labs/ch18-llm-fundamentals/check.py" "$ROOT/solutions/ch18"
python "$ROOT/labs/ch19-structured-tools/simulator.py"
python -m unittest discover -s "$ROOT/labs/ch19-structured-tools/tests" -v
python "$ROOT/labs/ch19-structured-tools/check.py" "$ROOT/solutions/ch19"
python "$ROOT/labs/ch20-rag/retriever.py"
python -m unittest discover -s "$ROOT/labs/ch20-rag/tests" -v
python "$ROOT/labs/ch20-rag/check.py" "$ROOT/solutions/ch20"
python "$ROOT/labs/ch21-agents/workflow.py"
python -m unittest discover -s "$ROOT/labs/ch21-agents/tests" -v
python "$ROOT/labs/ch21-agents/check.py" "$ROOT/solutions/ch21"
python "$ROOT/labs/ch22-evaluation/evaluator.py"
python -m unittest discover -s "$ROOT/labs/ch22-evaluation/tests" -v
python "$ROOT/solutions/ch23/reference.py"
python -m unittest discover -s "$ROOT/labs/ch23-llm-safety/tests" -v
python "$ROOT/solutions/ch24/reference.py"
python -m unittest discover -s "$ROOT/labs/ch24-llm-operations/tests" -v
python "$ROOT/solutions/ch25/reference.py"
python -m unittest discover -s "$ROOT/labs/ch25-ai-acceptance/tests" -v
python "$ROOT/solutions/ch26/reference.py"
python -m unittest discover -s "$ROOT/labs/ch26-security-review/tests" -v
python "$ROOT/solutions/ch27/reference.py"
python -m unittest discover -s "$ROOT/labs/ch27-pilot/tests" -v
python "$ROOT/solutions/ch28/reference.py"
python -m unittest discover -s "$ROOT/labs/ch28-handover/tests" -v
python "$ROOT/solutions/ch29/reference.py"
python -m unittest discover -s "$ROOT/labs/ch29-retrospective/tests" -v
python "$ROOT/solutions/ch30/reference.py"
python -m unittest discover -s "$ROOT/labs/ch30-logistics/tests" -v
python "$ROOT/solutions/ch31/reference.py"
python -m unittest discover -s "$ROOT/labs/ch31-restricted/tests" -v
python "$ROOT/solutions/ch32/reference.py"
python -m unittest discover -s "$ROOT/labs/ch32-support-rag/tests" -v
python "$ROOT/solutions/ch33/reference.py"
python -m unittest discover -s "$ROOT/labs/ch33-finance/tests" -v
for run in 1 2 3 4 5; do
    echo "Northwind acceptance run $run"
    python "$ROOT/capstone/northwind-engagement/acceptance.py"
done
python "$ROOT/solutions/ch34/reference.py"
python -m unittest discover -s "$ROOT/labs/ch34-northwind/tests" -v
python "$ROOT/solutions/ch35/reference.py"
python -m unittest discover -s "$ROOT/labs/ch35-career/tests" -v
printf '%s\n' 'Verification suite completed. Review each command output; environment-blocked checks remain unverified.'
