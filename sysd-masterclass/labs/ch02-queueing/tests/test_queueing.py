from __future__ import annotations

import unittest

from main import little_law, mm1_mean_system_time, simulate_bounded_queue


class QueueingTests(unittest.TestCase):
    def test_littles_law_returns_average_work(self) -> None:
        self.assertEqual(little_law(120, 0.25), 30)

    def test_littles_law_rejects_negative_input(self) -> None:
        with self.assertRaises(ValueError):
            little_law(-1, 0.25)

    def test_mm1_mean_time_rises_near_capacity(self) -> None:
        self.assertAlmostEqual(mm1_mean_system_time(80, 100), 0.05)
        self.assertAlmostEqual(mm1_mean_system_time(95, 100), 0.2)

    def test_mm1_rejects_unstable_arrival_rate(self) -> None:
        with self.assertRaises(ValueError):
            mm1_mean_system_time(100, 100)

    def test_bounded_queue_sheds_excess_and_drains(self) -> None:
        result = simulate_bounded_queue(
            [5, 5, 15, 5, 5], service_per_tick=8, capacity=12
        )
        self.assertEqual(
            result,
            {
                "accepted": 32,
                "completed": 32,
                "dropped": 3,
                "peak_queue": 12,
                "remaining": 0,
            },
        )

    def test_bounded_queue_rejects_invalid_batches(self) -> None:
        with self.assertRaises(ValueError):
            simulate_bounded_queue([2, -1], service_per_tick=1, capacity=2)


if __name__ == "__main__":
    unittest.main()
