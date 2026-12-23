#!/usr/bin/env python3
"""Recompute JSON calculations and compare their displayed Markdown values."""

from __future__ import annotations

import ast
import json
import math
import re
import subprocess
import sys
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parent.parent


def evaluate(node: ast.AST, names: dict[str, float]) -> float:
    if isinstance(node, ast.Expression):
        return evaluate(node.body, names)
    if isinstance(node, ast.Constant) and isinstance(node.value, (int, float)):
        return float(node.value)
    if isinstance(node, ast.Name) and node.id in names:
        return float(names[node.id])
    if isinstance(node, ast.BinOp):
        left = evaluate(node.left, names)
        right = evaluate(node.right, names)
        if isinstance(node.op, ast.Add):
            return left + right
        if isinstance(node.op, ast.Sub):
            return left - right
        if isinstance(node.op, ast.Mult):
            return left * right
        if isinstance(node.op, ast.Div):
            return left / right
        if isinstance(node.op, ast.Pow):
            return float(left**right)
    if isinstance(node, ast.UnaryOp):
        operand = evaluate(node.operand, names)
        if isinstance(node.op, ast.USub):
            return -operand
        if isinstance(node.op, ast.UAdd):
            return operand
    if (
        isinstance(node, ast.Call)
        and isinstance(node.func, ast.Name)
        and node.func.id == "min"
        and not node.keywords
        and node.args
    ):
        return min(evaluate(argument, names) for argument in node.args)
    raise ValueError(f"unsupported expression element: {ast.dump(node)}")


def main() -> int:
    calc_files = sorted((ROOT / "calc").glob("*.json"))
    if not calc_files:
        print("FAIL: no calc/*.json records found", file=sys.stderr)
        return 1
    records: dict[str, dict[str, Any]] = {}
    errors: list[str] = []
    for path in calc_files:
        try:
            doc = json.loads(path.read_text(encoding="utf-8"))
            for item in doc["calculations"]:
                ident = item["id"]
                if ident in records:
                    errors.append(f"duplicate calculation id {ident} ({path})")
                records[ident] = item
                got = evaluate(
                    ast.parse(item["expression"], mode="eval"), item["inputs"]
                )
                want = float(item["expected"])
                tolerance = float(item.get("tolerance", 1e-6))
                if not math.isclose(got, want, rel_tol=tolerance, abs_tol=tolerance):
                    errors.append(
                        f"{ident}: expression gives {got}, expected field says {want}"
                    )
            runner = doc.get("runner")
            if runner:
                runner_path = (ROOT / "calc" / runner).resolve()
                if (
                    ROOT / "calc" not in runner_path.parents
                    or not runner_path.is_file()
                ):
                    errors.append(
                        f"{path.relative_to(ROOT)}: runner must be an existing file inside calc/"
                    )
                else:
                    result = subprocess.run(
                        [sys.executable, str(runner_path)],
                        text=True,
                        capture_output=True,
                        check=False,
                    )
                    if result.returncode:
                        errors.append(
                            f"{runner_path.relative_to(ROOT)}: runner exited {result.returncode}: {result.stderr.strip()}"
                        )
                    else:
                        try:
                            runner_values = json.loads(result.stdout)
                            for item in doc["calculations"]:
                                key = item["result_name"]
                                if key not in runner_values:
                                    errors.append(
                                        f"{runner_path.relative_to(ROOT)}: output missing {key}"
                                    )
                                    continue
                                expected = evaluate(
                                    ast.parse(item["expression"], mode="eval"),
                                    item["inputs"],
                                )
                                if not math.isclose(
                                    float(runner_values[key]),
                                    expected,
                                    rel_tol=1e-9,
                                    abs_tol=1e-9,
                                ):
                                    errors.append(
                                        f"{runner_path.relative_to(ROOT)}: {key}={runner_values[key]} but data record computes {expected}"
                                    )
                        except (json.JSONDecodeError, TypeError, ValueError) as exc:
                            errors.append(
                                f"{runner_path.relative_to(ROOT)}: runner must print a JSON object: {exc}"
                            )
        except (
            KeyError,
            ValueError,
            TypeError,
            json.JSONDecodeError,
            ZeroDivisionError,
        ) as exc:
            errors.append(
                f"{path.relative_to(ROOT)}: invalid calculation record: {exc}"
            )
    md_files = (
        list((ROOT / "chapters").rglob("*.md"))
        + list((ROOT / "designs").rglob("*.md"))
        + list((ROOT / "exercises").rglob("*.md"))
        + list((ROOT / "capstone").rglob("*.md"))
    )
    occurrences: dict[str, list[tuple[Path, str]]] = {}
    for path in md_files:
        text = path.read_text(encoding="utf-8")
        for match in re.finditer(
            r"<!--\s*calc:\s*([A-Za-z0-9_.-]+)\s*-->\s*\n([^\n]+)", text
        ):
            occurrences.setdefault(match.group(1), []).append((path, match.group(2)))
    for ident, item in records.items():
        found = occurrences.get(ident, [])
        if len(found) != 1:
            errors.append(
                f"{ident}: expected one prose marker/result, found {len(found)}"
            )
            continue
        path, line = found[0]
        result_name = re.escape(item["result_name"])
        unit = re.escape(item.get("units", ""))
        unit_boundary = r"(?![\w/])" if unit else ""
        displayed_unit = rf"\s*{unit}{unit_boundary}" if unit else ""
        value_match = re.search(
            rf"{result_name}\s*=\s*(-?[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?){displayed_unit}",
            line,
        )
        if not value_match:
            errors.append(
                f"{ident}: missing displayed {item['result_name']} value in {path.relative_to(ROOT)}: {line}"
            )
            continue
        shown = float(value_match.group(1))
        tolerance = float(item.get("display_tolerance", item.get("tolerance", 1e-6)))
        computed = evaluate(ast.parse(item["expression"], mode="eval"), item["inputs"])
        if not math.isclose(shown, computed, rel_tol=tolerance, abs_tol=tolerance):
            errors.append(
                f"{ident}: prose shows {shown}, computed {computed} in {path.relative_to(ROOT)}"
            )
    for ident in occurrences.keys() - records.keys():
        errors.append(f"prose references unknown calculation id {ident}")
    if errors:
        print("Calculation verification failed:", file=sys.stderr)
        print("\n".join(f"- {e}" for e in errors), file=sys.stderr)
        return 1
    print(f"Verified {len(records)} calculations across {len(calc_files)} files.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
