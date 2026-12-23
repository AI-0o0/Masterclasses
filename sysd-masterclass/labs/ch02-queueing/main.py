#!/usr/bin/env python3
"""Deterministic examples for Little's Law and simplified queueing."""

from __future__ import annotations

from math import isfinite


def little_law(arrival_rate_per_second: float, mean_time_seconds: float) -> float:
    if not isfinite(arrival_rate_per_second) or not isfinite(mean_time_seconds):
        raise ValueError("rate and time must be finite")
    if arrival_rate_per_second < 0 or mean_time_seconds < 0:
        raise ValueError("rate and time must be nonnegative")
    return arrival_rate_per_second * mean_time_seconds


def mm1_mean_system_time(
    arrival_rate_per_second: float, service_rate_per_second: float
) -> float:
    if not isfinite(arrival_rate_per_second) or not isfinite(service_rate_per_second):
        raise ValueError("rates must be finite")
    if arrival_rate_per_second < 0 or service_rate_per_second <= 0:
        raise ValueError("arrival rate must be nonnegative and service rate positive")
    if arrival_rate_per_second >= service_rate_per_second:
        raise ValueError(
            "M/M/1 steady-state mean requires arrival rate below service rate"
        )
    return 1.0 / (service_rate_per_second - arrival_rate_per_second)


def simulate_bounded_queue(
    arrivals_per_tick: list[int], service_per_tick: int, capacity: int
) -> dict[str, int]:
    if service_per_tick <= 0 or capacity < 0:
        raise ValueError("service_per_tick must be positive and capacity nonnegative")
    if any(not isinstance(value, int) or value < 0 for value in arrivals_per_tick):
        raise ValueError("arrival batches must be nonnegative integers")

    waiting = accepted = completed = dropped = peak_queue = 0
    for arrivals in arrivals_per_tick:
        admitted = min(arrivals, capacity - waiting)
        accepted += admitted
        dropped += arrivals - admitted
        waiting += admitted
        peak_queue = max(peak_queue, waiting)
        served = min(waiting, service_per_tick)
        completed += served
        waiting -= served

    return {
        "accepted": accepted,
        "completed": completed,
        "dropped": dropped,
        "peak_queue": peak_queue,
        "remaining": waiting,
    }


def main() -> None:
    inflight = little_law(120, 0.25)
    at_80 = mm1_mean_system_time(80, 100) * 1000
    at_95 = mm1_mean_system_time(95, 100) * 1000
    burst = simulate_bounded_queue([5, 5, 15, 5, 5], service_per_tick=8, capacity=12)

    print(f"Little's Law (120 requests/s × 0.25 s): {inflight:.0f} requests")
    print(f"M/M/1 mean system time (λ=80, μ=100 requests/s): {at_80:.1f} ms")
    print(f"M/M/1 mean system time (λ=95, μ=100 requests/s): {at_95:.1f} ms")
    print(
        "Bounded burst (capacity 12 jobs, service 8 jobs/tick): "
        f"accepted={burst['accepted']}; completed={burst['completed']}; "
        f"dropped={burst['dropped']}; peak_queue={burst['peak_queue']} jobs"
    )


if __name__ == "__main__":
    main()
