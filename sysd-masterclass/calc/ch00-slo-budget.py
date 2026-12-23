"""Recompute the chapter 00 request and time error budgets.

All values are instructional scenario assumptions, not production guarantees.
"""

from __future__ import annotations

import json

OBJECTIVE = 0.999
WINDOW_DAYS = 30
VALID_REQUESTS = 100_000_000
SECONDS_PER_DAY = 24 * 60 * 60


def calculate() -> dict[str, int | float]:
    bad_fraction = 1.0 - OBJECTIVE
    window_seconds = WINDOW_DAYS * SECONDS_PER_DAY
    return {
        "objective": OBJECTIVE,
        "window_days": WINDOW_DAYS,
        "valid_requests": VALID_REQUESTS,
        "allowed_bad_requests": int(VALID_REQUESTS * bad_fraction),
        "time_budget_seconds": int(window_seconds * bad_fraction),
        "time_budget_minutes": round(window_seconds * bad_fraction / 60, 1),
        "quiz_error_budget_requests": round(50_000_000 * bad_fraction),
    }


if __name__ == "__main__":
    print(json.dumps(calculate(), sort_keys=True, separators=(",", ":")))
