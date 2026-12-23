import unittest

import main


class EstimationTests(unittest.TestCase):
    def test_daily_average_and_peak_preserve_workload_count(self) -> None:
        average = main.average_rate(1_200_000)
        self.assertAlmostEqual(average * main.SECONDS_PER_DAY, 1_200_000)
        self.assertAlmostEqual(main.peak_rate(average, 6), 83.3333333333)

    def test_storage_scales_with_retention_and_replicas(self) -> None:
        one_day = main.storage_bytes(1_200_000, 25_000, 1)
        ninety_days = main.storage_bytes(1_200_000, 25_000, 90)
        self.assertEqual(ninety_days, one_day * 90)
        self.assertEqual(ninety_days * 3, 8_100_000_000_000)

    def test_fanout_and_wire_overhead_increase_egress(self) -> None:
        event_qps = main.peak_rate(main.average_rate(1_200_000), 6)
        deliveries_qps = event_qps * 6
        payload_mbps = main.wire_mbps(deliveries_qps, 25_000, 0)
        framed_mbps = main.wire_mbps(deliveries_qps, 25_000, 0.15)
        self.assertGreater(deliveries_qps, event_qps)
        self.assertGreater(framed_mbps, payload_mbps)
        self.assertAlmostEqual(framed_mbps, 115)

    def test_littles_law_uses_mean_arrival_and_time(self) -> None:
        self.assertEqual(main.mean_inflight(500, 0.3), 150)

    def test_power_of_two_bound_does_not_understate_value(self) -> None:
        bound = main.upper_power_of_two(9_720_000_000_000)
        self.assertGreaterEqual(bound, 9_720_000_000_000)
        self.assertEqual(bound, 1 << 44)

    def test_distinct_product_scenarios_have_expected_peak_units(self) -> None:
        result = main.estimates()
        self.assertAlmostEqual(result["url_shortener_peak_redirect_qps"], 1157.4074)
        self.assertAlmostEqual(result["chat_peak_delivery_attempts"], 5555.5556)
        self.assertEqual(result["object_storage_30d_logical_tb"], 15)
        self.assertAlmostEqual(result["payment_peak_transfer_tps"], 185.1852)

    def test_invalid_inputs_are_rejected(self) -> None:
        with self.assertRaises(ValueError):
            main.peak_rate(10, 0.5)
        with self.assertRaises(ValueError):
            main.storage_bytes(-1, 100, 30)


if __name__ == "__main__":
    unittest.main()
