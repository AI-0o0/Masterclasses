"""Regression tests for the repository's documentation verification scripts.

These tests deliberately exercise the same commands used by the local quality
gate. They are standard-library-only so a fresh Python installation is enough.
"""

from __future__ import annotations

import ast
import importlib.util
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from types import ModuleType

ROOT = Path(__file__).resolve().parents[1]


def run(*args: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        list(args), cwd=ROOT, text=True, capture_output=True, check=False
    )


def run_isolated(
    script: str,
    files: dict[str, str],
    *args: str,
    path: str | None = None,
    executables: dict[str, str] | None = None,
) -> subprocess.CompletedProcess[str]:
    """Run a repository checker against a disposable minimal repository."""
    with tempfile.TemporaryDirectory(prefix="verifier-fixture-") as directory:
        fixture = Path(directory)
        script_dir = fixture / "scripts"
        script_dir.mkdir()
        (script_dir / script).write_text(
            (ROOT / "scripts" / script).read_text(encoding="utf-8"),
            encoding="utf-8",
        )
        for relative, content in files.items():
            target = fixture / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(content, encoding="utf-8")
        if executables is not None:
            executable_dir = fixture / "fake-bin"
            executable_dir.mkdir()
            for name, content in executables.items():
                executable = executable_dir / name
                executable.write_text(content, encoding="utf-8")
                executable.chmod(0o755)
            path = str(executable_dir)
        environment = None
        if path is not None:
            import os

            environment = {**os.environ, "PATH": path}
        return subprocess.run(
            [sys.executable, str(script_dir / script), *args],
            cwd=fixture,
            env=environment,
            text=True,
            capture_output=True,
            check=False,
        )


class VerifierCommandTests(unittest.TestCase):
    def test_math_checker_passes_current_records(self) -> None:
        result = run(sys.executable, "scripts/check-math.py")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Verified", result.stdout)

    def test_relative_link_checker_passes_current_docs(self) -> None:
        result = run("bash", "scripts/check-links.sh")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Checked relative links", result.stdout)

    def test_chapter_zero_structure_passes(self) -> None:
        result = run(sys.executable, "scripts/check-structure.py", "--chapter", "0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Structure passed for 1 chapter(s).", result.stdout)

    def test_mermaid_checker_parses_current_diagrams(self) -> None:
        result = run("bash", "scripts/check-diagrams.sh")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Parsed", result.stdout)


class MathEvaluatorSafetyTests(unittest.TestCase):
    module: ModuleType

    @classmethod
    def setUpClass(cls) -> None:
        path = ROOT / "scripts" / "check-math.py"
        spec = importlib.util.spec_from_file_location("check_math", path)
        if spec is None or spec.loader is None:
            raise RuntimeError(f"cannot load {path}")
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        cls.module = module

    def test_evaluator_handles_arithmetic(self) -> None:
        expression = ast.parse("(requests * bytes_per_request) / seconds", mode="eval")
        result = self.module.evaluate(
            expression,
            {"requests": 2_000, "bytes_per_request": 2_048, "seconds": 1},
        )
        self.assertEqual(result, 4_096_000)

    def test_evaluator_rejects_function_calls(self) -> None:
        expression = ast.parse("__import__('os').getcwd()", mode="eval")
        with self.assertRaises(ValueError):
            self.module.evaluate(expression, {})

    def test_evaluator_allows_min_for_capacity_limits(self) -> None:
        expression = ast.parse("min(api, database, cache)", mode="eval")
        self.assertEqual(
            self.module.evaluate(expression, {"api": 6000, "database": 2400, "cache": 8000}),
            2400,
        )


class CheckerRegressionTests(unittest.TestCase):
    def test_math_checker_rejects_wrong_units(self) -> None:
        result = run_isolated(
            "check-math.py",
            {
                "calc/example.json": '{"calculations":[{"id":"example","expression":"5","inputs":{},"expected":5,"result_name":"rate","units":"bytes/s"}]}',
                "chapters/example.md": "<!-- calc: example -->\nrate=5 requests/s.\n",
            },
        )
        self.assertNotEqual(
            result.returncode, 0, "units must agree with the calculation record"
        )

    def test_math_checker_rejects_missing_units(self) -> None:
        result = run_isolated(
            "check-math.py",
            {
                "calc/example.json": '{"calculations":[{"id":"example","expression":"5","inputs":{},"expected":5,"result_name":"rate","units":"bytes/s"}]}',
                "chapters/example.md": "<!-- calc: example -->\nrate=5.\n",
            },
        )
        self.assertNotEqual(
            result.returncode, 0, "a dimensional result must display its unit"
        )

    def test_math_checker_rejects_unit_prefix_match(self) -> None:
        result = run_isolated(
            "check-math.py",
            {
                "calc/example.json": '{"calculations":[{"id":"example","expression":"5","inputs":{},"expected":5,"result_name":"rate","units":"requests"}]}',
                "chapters/example.md": "<!-- calc: example -->\nrate=5 requests/s.\n",
            },
        )
        self.assertNotEqual(
            result.returncode, 0, "unit prefixes must not satisfy a different unit"
        )

    def test_link_checker_prunes_dependency_markdown(self) -> None:
        result = run_isolated(
            "check-links.py",
            {
                "README.md": "[guide](guide.md)\n",
                "guide.md": "# Guide\n",
                "node_modules/vendor/README.md": "[broken](missing.md)\n",
            },
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Checked relative links in 2 Markdown files.", result.stdout)

    def test_mermaid_checker_prunes_dependency_markdown(self) -> None:
        result = run_isolated(
            "check-diagrams.py",
            {
                "README.md": "```mermaid\ngraph TD\n A-->B\n```\n",
                "node_modules/vendor/README.md": "```mermaid\nnot a valid diagram\n```\n",
            },
            executables={"mmdc": "#!/bin/sh\nexit 0\n"},
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Parsed 1 Mermaid diagrams", result.stdout)

    def test_link_checker_ignores_links_inside_fenced_code(self) -> None:
        result = run_isolated(
            "check-links.py",
            {
                "README.md": "Example:\n\n```markdown\n[not a real link](missing.md)\n```\n"
            },
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_link_checker_ignores_fenced_headings_as_anchors(self) -> None:
        result = run_isolated(
            "check-links.py",
            {
                "README.md": "[details](guide.md#real-section)\n",
                "guide.md": "```markdown\n## Real Section\n```\n",
            },
        )
        self.assertNotEqual(
            result.returncode, 0, "fenced heading must not satisfy a real anchor"
        )
        self.assertIn("missing anchor #real-section", result.stderr)

    def test_link_checker_rejects_existing_targets_outside_repository(self) -> None:
        result = run_isolated(
            "check-links.py",
            {"README.md": "[outside](../secret.md)\n", "../secret.md": "# Exists\n"},
        )
        self.assertNotEqual(
            result.returncode, 0, "relative links must remain within repository root"
        )

    def test_structure_checker_requires_at_least_one_concept(self) -> None:
        chapter = (
            "## Overview\n## Learning Objectives\n"
            "## Mid-chapter exercise: one\n## Mid-chapter exercise: two\n"
            "## Chapter Design Project\n## Recap\n"
            "## Self-check quiz\n## Further reading\n"
        )
        result = run_isolated(
            "check-structure.py",
            {"chapters/part1-foundations/00-how-to-approach-system-design.md": chapter},
            "--chapter",
            "0",
        )
        self.assertNotEqual(
            result.returncode, 0, "a chapter without concept sections is incomplete"
        )

    def test_structure_checker_enforces_concept_section_order(self) -> None:
        chapter = (
            "## Overview\n## Learning Objectives\n## Concept: Ordering\n"
            "### Tradeoffs\n### Numbers and worked example\n"
            "### Failure walkthrough\n### Lab or verified calculation\n"
            "### Common misconceptions\n### What breaks at 10x and 100x\n"
            "### Interview questions\n## Mid-chapter exercise: one\n"
            "## Mid-chapter exercise: two\n## Chapter Design Project\n"
            "## Recap\n## Self-check quiz\n## Further reading\n"
        )
        result = run_isolated(
            "check-structure.py",
            {"chapters/part1-foundations/00-how-to-approach-system-design.md": chapter},
            "--chapter",
            "0",
        )
        self.assertNotEqual(
            result.returncode, 0, "template subsections must appear in prescribed order"
        )

    def test_mermaid_checker_does_not_pass_when_unverified(self) -> None:
        result = run_isolated(
            "check-diagrams.py",
            {"README.md": "```mermaid\ngraph LR\n A-->B\n```\n"},
            path="",
        )
        self.assertNotEqual(
            result.returncode, 0, "missing parser cannot be reported as a passing check"
        )
        self.assertIn("UNVERIFIED", result.stdout)


if __name__ == "__main__":
    unittest.main()
