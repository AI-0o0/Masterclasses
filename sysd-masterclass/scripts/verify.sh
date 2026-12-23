#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"

lab_count=0
while IFS= read -r -d '' lab; do
  lab_count=$((lab_count + 1))
  printf '==> %s: unit tests\n' "$lab"
  (cd "$lab" && python3 -m unittest discover -s tests -v)
  out=$(mktemp)
  trap 'rm -f "$out"' EXIT
  (cd "$lab" && python3 main.py) > "$out"
  if ! diff -u "$lab/expected-output.txt" "$out"; then
    echo "Expected output mismatch: $lab" >&2
    exit 1
  fi
  rm -f "$out"
  trap - EXIT
done < <(find labs -mindepth 1 -maxdepth 1 -type d -print0 | sort -z)
if [[ $lab_count -eq 0 ]]; then
  echo 'No labs found.' >&2
  exit 1
fi

python3 scripts/check-math.py
python3 -m unittest discover -s tests -v
bash scripts/check-links.sh
bash scripts/check-structure.sh
bash scripts/check-diagrams.sh
echo 'All runnable course checks passed.'
