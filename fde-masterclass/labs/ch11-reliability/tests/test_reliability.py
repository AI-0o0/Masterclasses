import sys
import subprocess
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
sys.path.insert(0, str(LAB))
from reliability import CircuitBreaker, bounded_wait, retry_delay


class RetryTests(unittest.TestCase):
    def test_demo_matches_expected_output(self):
        result = subprocess.run([sys.executable, str(LAB / "reliability.py")],
                                check=True, capture_output=True, text=True)
        expected = (LAB / "expected-output.txt").read_text(encoding="utf-8")
        self.assertEqual(result.stdout, expected)

    def test_exponential_delay_is_capped_and_jitter_is_injected(self):
        self.assertEqual(retry_delay(0, base_seconds=2, cap_seconds=5, jitter_fraction=.5), 1)
        self.assertEqual(retry_delay(4, base_seconds=2, cap_seconds=5, jitter_fraction=1), 5)

    def test_rate_limit_wait_and_deadline(self):
        self.assertEqual(bounded_wait(0, base_seconds=1, cap_seconds=8, retry_after=3,
                                      remaining_seconds=4), 3)
        self.assertIsNone(bounded_wait(0, base_seconds=1, cap_seconds=8, retry_after=5,
                                       remaining_seconds=4))

    def test_bad_jitter_rejected(self):
        with self.assertRaises(ValueError):
            retry_delay(0, base_seconds=1, cap_seconds=8, jitter_fraction=1.1)


class CircuitTests(unittest.TestCase):
    def test_closed_opens_half_open_and_recovers(self):
        breaker=CircuitBreaker(failure_threshold=2, open_seconds=10)
        breaker.record(success=False, now=0)
        self.assertEqual(breaker.state(0), "closed")
        breaker.record(success=False, now=1)
        self.assertEqual(breaker.state(2), "open")
        self.assertFalse(breaker.allow(10))
        self.assertEqual(breaker.state(11), "half-open")
        breaker.record(success=True, now=11)
        self.assertEqual(breaker.state(12), "closed")

    def test_failed_half_open_probe_reopens(self):
        breaker=CircuitBreaker(failure_threshold=1, open_seconds=2)
        breaker.record(success=False, now=0)
        breaker.record(success=False, now=2)
        self.assertEqual(breaker.state(3), "open")


if __name__ == "__main__":
    unittest.main()
