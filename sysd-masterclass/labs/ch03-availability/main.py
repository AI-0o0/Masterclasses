#!/usr/bin/env python3
"""Seeded availability simulation for a few explicit dependency models."""

from __future__ import annotations

import random


def trial_success(probability: float, rng: random.Random) -> bool:
    if not 0.0 <= probability <= 1.0:
        raise ValueError("availability probability must be between zero and one")
    return rng.random() < probability


def simulate_serial(probabilities: tuple[float, ...], trials: int, seed: int) -> int:
    if trials <= 0 or not probabilities:
        raise ValueError("trials and component list must be nonempty")
    rng = random.Random(seed)
    return sum(all(trial_success(p, rng) for p in probabilities) for _ in range(trials))


def simulate_parallel(
    zones: tuple[float, float], router: float, trials: int, seed: int
) -> int:
    if trials <= 0:
        raise ValueError("trials must be positive")
    rng = random.Random(seed)
    successes = 0
    for _ in range(trials):
        zone_up = trial_success(zones[0], rng) or trial_success(zones[1], rng)
        router_up = trial_success(router, rng)
        successes += zone_up and router_up
    return successes


def simulate_common_cause(
    zone_availability: float,
    common_cause_probability: float,
    trials: int,
    seed: int,
) -> int:
    if trials <= 0:
        raise ValueError("trials must be positive")
    rng = random.Random(seed)
    successes = 0
    for _ in range(trials):
        shared_fault = trial_success(common_cause_probability, rng)
        zone_a_up = trial_success(zone_availability, rng)
        zone_b_up = trial_success(zone_availability, rng)
        successes += not shared_fault and (zone_a_up or zone_b_up)
    return successes


def percentage(successes: int, trials: int) -> float:
    if trials <= 0 or not 0 <= successes <= trials:
        raise ValueError("successes must be within a positive trial count")
    return successes / trials * 100.0


def main() -> None:
    trials = 100_000
    serial_successes = simulate_serial(
        (0.9999, 0.9998, 0.9995, 0.999), trials, seed=202603
    )
    parallel_successes = simulate_parallel((0.999, 0.999), 0.9995, trials, seed=202604)
    common_successes = simulate_common_cause(0.999, 0.0005, trials, seed=202605)
    print(f"Seeded trials per model: {trials}")
    print(
        f"Serial four-stage path: {serial_successes}/{trials} = {percentage(serial_successes, trials):.4f}%"
    )
    print(
        f"Two zones plus required router: {parallel_successes}/{trials} = {percentage(parallel_successes, trials):.4f}%"
    )
    print(
        f"Two zones with common-cause event: {common_successes}/{trials} = {percentage(common_successes, trials):.4f}%"
    )


if __name__ == "__main__":
    main()
