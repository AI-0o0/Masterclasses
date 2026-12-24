"""Small deterministic reliability primitives for the Chapter 11 lab."""
from dataclasses import dataclass


def main() -> None:
    waits = [retry_delay(i, base_seconds=1, cap_seconds=8, jitter_fraction=1)
             for i in range(3)]
    rate_wait = bounded_wait(0, base_seconds=1, cap_seconds=8, retry_after=3,
                             remaining_seconds=5)
    breaker = CircuitBreaker(failure_threshold=1, open_seconds=2)
    breaker.record(success=False, now=0)
    opened = breaker.state(1)
    half_open = breaker.state(2)
    breaker.record(success=True, now=2)
    print(f"Retry policy demo: waits={waits}")
    print(f"Rate-limit wait within deadline: {rate_wait}")
    print(f"Circuit demo: {opened} -> {half_open} -> {breaker.state(3)}")


def retry_delay(attempt: int, *, base_seconds: float, cap_seconds: float,
                jitter_fraction: float = 0.0) -> float:
    """Return capped exponential delay with caller-supplied [0, 1] full-jitter sample."""
    if attempt < 0 or base_seconds < 0 or cap_seconds < 0:
        raise ValueError("attempt and delay bounds must be non-negative")
    if not 0 <= jitter_fraction <= 1:
        raise ValueError("jitter_fraction must be between 0 and 1")
    return min(cap_seconds, base_seconds * (2 ** attempt)) * jitter_fraction


def bounded_wait(attempt: int, *, base_seconds: float, cap_seconds: float,
                 retry_after: float | None, remaining_seconds: float,
                 jitter_fraction: float = 1.0) -> float | None:
    """Honor server retry-after when supplied; return None if wait exceeds deadline."""
    if remaining_seconds < 0 or (retry_after is not None and retry_after < 0):
        raise ValueError("remaining time and retry-after must be non-negative")
    wait = retry_after if retry_after is not None else retry_delay(
        attempt, base_seconds=base_seconds, cap_seconds=cap_seconds,
        jitter_fraction=jitter_fraction)
    return wait if wait <= remaining_seconds else None


@dataclass
class CircuitBreaker:
    """Minimal closed/open/half-open breaker; caller supplies time and outcomes."""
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


if __name__ == "__main__":
    main()
