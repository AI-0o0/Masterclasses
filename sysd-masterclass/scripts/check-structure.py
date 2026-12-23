#!/usr/bin/env python3
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PARTS = {
    **{n: "part1-foundations" for n in range(0, 5)},
    **{n: "part2-building-blocks" for n in range(5, 12)},
    **{n: "part3-distributed-theory" for n in range(12, 19)},
    **{n: "part4-patterns-operations" for n in range(19, 26)},
    **{n: "part5-case-studies-capstone" for n in range(26, 42)},
}
SLUGS = {
    0: "how-to-approach-system-design",
    1: "estimation-and-numbers",
    2: "performance-fundamentals",
    3: "availability-and-reliability-math",
    4: "scalability-basics",
    5: "networking-and-delivery",
    6: "load-balancing-and-service-discovery",
    7: "caching",
    8: "databases-storage-engines-and-modeling",
    9: "messaging-queues-and-streams",
    10: "storage-search-and-specialized-stores",
    11: "rate-limiting-and-traffic-management",
    12: "distributed-systems-fundamentals",
    13: "replication",
    14: "partitioning",
    15: "consistency-models-and-cap",
    16: "time-clocks-and-ordering",
    17: "consensus",
    18: "transactions-and-distributed-transactions",
    19: "resilience-patterns",
    20: "architecture-styles",
    21: "data-pipelines-and-analytics-systems",
    22: "multi-region-disaster-recovery-and-cells",
    23: "observability-and-operations",
    24: "deployments-and-migrations",
    25: "security-privacy-and-cost-in-design",
    26: "url-shortener",
    27: "distributed-rate-limiter-service",
    28: "dynamo-style-key-value-store",
    29: "chat-and-presence-system",
    30: "news-feed-timeline",
    31: "notification-system",
    32: "file-storage-and-sync",
    33: "search-autocomplete-and-typeahead",
    34: "video-upload-and-streaming-pipeline",
    35: "ticket-booking-inventory-reservation",
    36: "ride-hailing-geo-matching",
    37: "web-crawler-and-distributed-job-scheduler",
    38: "metrics-and-monitoring-system",
    39: "payment-processing-system",
    40: "ledgerly-at-scale",
    41: "interview-playbook",
}
CASE_HEADINGS = [
    "Problem and scope (what is in and out)",
    "Requirements (functional, non-functional with targets)",
    "Estimation (traffic, storage, bandwidth, with derivations)",
    "API design",
    "Data model and storage choice (with alternatives rejected)",
    "High-level architecture (Mermaid diagram)",
    "Deep dives (2-4 hardest parts, each with tradeoffs and numbers)",
    "Consistency, ordering, and idempotency decisions",
    "Failure modes and mitigations (a table: failure, impact, detection, mitigation)",
    "Scaling path (what you build first, what changes at 10x and 100x)",
    "Security and abuse considerations",
    "Observability and SLOs",
    "Cost sketch",
    "What we deliberately did not build, and alternatives",
    "Interview variant: how to present this in 45 minutes (timeline and pitfalls)",
]


def check(path: Path, number: int, errors: list[str]) -> None:
    text = path.read_text(encoding="utf-8")
    rel = path.relative_to(ROOT)
    heads = [line[3:].strip() for line in text.splitlines() if line.startswith("## ")]
    for required in (
        "Overview",
        "Learning Objectives",
        "Recap",
        "Self-check quiz",
        "Further reading",
    ):
        if not any(h.lower() == required.lower() for h in heads):
            errors.append(f"{rel}: missing ## {required}")
    exercises = sum(h.lower().startswith("mid-chapter exercise:") for h in heads)
    if not 2 <= exercises <= 4:
        errors.append(f"{rel}: expected 2-4 mid-chapter exercises, found {exercises}")
    if not any(h.lower() == "chapter design project" for h in heads):
        errors.append(f"{rel}: missing ## Chapter Design Project")
    parts = re.split(r"(?=^## (?!#))", text, flags=re.M)
    concepts = [part for part in parts if part.startswith("## Concept:")]
    if not concepts:
        errors.append(f"{rel}: expected at least one ## Concept: section")
    required_concepts = (
        "Numbers and worked example",
        "Tradeoffs",
        "Failure walkthrough",
        "Lab or verified calculation",
        "Common misconceptions",
        "What breaks at 10x and 100x",
        "Interview questions",
    )
    for part in concepts:
        label = part.splitlines()[0]
        found = [
            match.group(1) for match in re.finditer(r"^### (.+?)\s*$", part, flags=re.M)
        ]
        normalized = [heading.casefold() for heading in found]
        expected = [heading.casefold() for heading in required_concepts]
        positions = [
            normalized.index(heading) if heading in normalized else -1
            for heading in expected
        ]
        for heading, position in zip(required_concepts, positions, strict=True):
            if position == -1:
                errors.append(f"{rel}: {label} missing ### {heading}")
        present_positions = [position for position in positions if position >= 0]
        if present_positions != sorted(present_positions):
            errors.append(
                f"{rel}: {label} required concept subsections are out of order"
            )
    if 26 <= number <= 40:
        actual = [h for h in heads if h in CASE_HEADINGS]
        if actual != CASE_HEADINGS:
            errors.append(
                f"{rel}: case-study framework headings missing, reordered, or duplicated"
            )
    if number == 40:
        if len(re.findall(r"^### ADR-\d{3}:", text, flags=re.M)) < 12:
            errors.append(f"{rel}: capstone needs at least 12 ADR headings")
        failure_heading = re.search(
            r"^### Failure modes and mitigations.*$", text, flags=re.M
        )
        if failure_heading:
            table_area = text[failure_heading.end() :]
            failure_rows = [
                line
                for line in table_area.splitlines()
                if line.startswith("|") and line.count("|") >= 4
            ]
            if len(failure_rows) < 27:
                errors.append(
                    f"{rel}: capstone failure table should have header/separator plus at least 25 failure rows"
                )


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--chapter", type=int, help="check only one numbered chapter")
    parser.add_argument(
        "--present",
        action="store_true",
        help="check only chapter files currently present; use the default mode for the full 42-unit gate",
    )
    args = parser.parse_args()
    errors: list[str] = []
    if args.chapter is not None and args.present:
        parser.error("--chapter and --present cannot be used together")
    if args.present:
        nums = []
        for candidate in sorted((ROOT / "chapters").glob("part*/*.md")):
            match = re.match(r"^(\d{2})-", candidate.name)
            if not match:
                errors.append(
                    f"{candidate.relative_to(ROOT)}: chapter filename must start with a two-digit unit number"
                )
                continue
            number = int(match.group(1))
            if number not in PARTS:
                errors.append(
                    f"{candidate.relative_to(ROOT)}: unknown chapter number {number}"
                )
                continue
            expected = (
                ROOT / "chapters" / PARTS[number] / f"{number:02d}-{SLUGS[number]}.md"
            )
            if candidate != expected:
                errors.append(
                    f"{candidate.relative_to(ROOT)}: expected path {expected.relative_to(ROOT)}"
                )
                continue
            nums.append(number)
        if len(nums) != len(set(nums)):
            errors.append("duplicate numbered chapter files found")
        if not nums:
            errors.append("no chapter files found")
    else:
        nums = [args.chapter] if args.chapter is not None else list(range(42))
    for n in nums:
        if n not in PARTS:
            errors.append(f"unknown chapter number {n}")
            continue
        path = ROOT / "chapters" / PARTS[n] / f"{n:02d}-{SLUGS[n]}.md"
        if not path.exists():
            errors.append(f"missing chapter file {path.relative_to(ROOT)}")
        else:
            check(path, n, errors)
    if errors:
        print("Structure check failed:", file=sys.stderr)
        print("\n".join(f"- {e}" for e in errors), file=sys.stderr)
        return 1
    scope = "present chapter(s)" if args.present else "chapter(s)"
    print(f"Structure passed for {len(nums)} {scope}.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
