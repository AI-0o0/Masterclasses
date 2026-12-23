from __future__ import annotations

import random
import unittest

from main import (
    percentage,
    simulate_common_cause,
    simulate_parallel,
    simulate_serial,
    trial_success,
)


class AvailabilitySimulationTests(unittest.TestCase):
    def test_simulation_is_reproducible_for_seed(self) -> None:
        self.assertEqual(
            simulate_serial((0.9, 0.8), 1000, 42), simulate_serial((0.9, 0.8), 1000, 42)
        )

    def test_perfect_serial_components_always_succeed(self) -> None:
        self.assertEqual(simulate_serial((1.0, 1.0), 100, 7), 100)

    def test_perfect_parallel_zone_survives_other_zone_failure(self) -> None:
        self.assertEqual(simulate_parallel((1.0, 0.0), 1.0, 100, 9), 100)

    def test_common_cause_zero_matches_parallel_redundancy(self) -> None:
        successes = simulate_common_cause(0.9, 0.0, 1000, 5)
        self.assertGreater(successes, 970)

    def test_percentage_and_probability_validation(self) -> None:
        self.assertEqual(percentage(25, 100), 25.0)
        with self.assertRaises(ValueError):
            trial_success(1.1, random.Random(1))
        with self.assertRaises(ValueError):
            percentage(2, 1)


if __name__ == "__main__":
    unittest.main()
