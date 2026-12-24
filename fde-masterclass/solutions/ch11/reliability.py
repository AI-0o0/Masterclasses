"""Reference implementation for the deterministic Chapter 11 reliability lab."""
from dataclasses import dataclass


def retry_delay(attempt: int, *, base_seconds: float, cap_seconds: float,
                jitter_fraction: float = 0.0) -> float:
    if attempt < 0 or base_seconds < 0 or cap_seconds < 0:
        raise ValueError("attempt and delay bounds must be non-negative")
    if not 0 <= jitter_fraction <= 1:
        raise ValueError("jitter_fraction must be between 0 and 1")
    return min(cap_seconds, base_seconds * (2 ** attempt)) * jitter_fraction


def bounded_wait(attempt: int, *, base_seconds: float, cap_seconds: float,
                 retry_after: float | None, remaining_seconds: float,
                 jitter_fraction: float = 1.0) -> float | None:
    if remaining_seconds < 0 or (retry_after is not None and retry_after < 0):
        raise ValueError("remaining time and retry-after must be non-negative")
    wait = retry_after if retry_after is not None else retry_delay(
        attempt, base_seconds=base_seconds, cap_seconds=cap_seconds,
        jitter_fraction=jitter_fraction)
    return wait if wait <= remaining_seconds else None


@dataclass
class CircuitBreaker:
    failure_threshold: int
    open_seconds: float
    failures: int = 0
    opened_at: float | None = None

    def __post_init__(self) -> None:
        if self.failure_threshold < 1 or self.open_seconds < 0:
            raise ValueError("threshold must be positive and open_seconds non-negative")

    def state(self, now: float) -> str:
        if self.opened_at is None:
            return "closed"
        return "half-open" if now >= self.opened_at + self.open_seconds else "open"

    def allow(self, now: float) -> bool:
        return self.state(now) != "open"

    def record(self, *, success: bool, now: float) -> None:
        if not self.allow(now):
            raise RuntimeError("call blocked while circuit is open")
        if success:
            self.failures = 0
            self.opened_at = None
        elif self.state(now) == "half-open" or self.failures + 1 >= self.failure_threshold:
            self.opened_at = now
            self.failures = self.failure_threshold
        else:
            self.failures += 1
