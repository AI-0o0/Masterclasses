"""Deterministic, standard-library workload estimation example."""

from __future__ import annotations

import math

SECONDS_PER_DAY = 86_400
BYTES_PER_GB = 1_000_000_000
BYTES_PER_TB = 1_000_000_000_000


def average_rate(count_per_day: float) -> float:
    return count_per_day / SECONDS_PER_DAY


def peak_rate(average_per_second: float, peak_factor: float) -> float:
    if peak_factor < 1:
        raise ValueError("peak_factor must be at least 1")
    return average_per_second * peak_factor


def storage_bytes(count_per_day: float, bytes_per_record: float, days: float) -> float:
    if min(count_per_day, bytes_per_record, days) < 0:
        raise ValueError("storage inputs must be non-negative")
    return count_per_day * bytes_per_record * days


def wire_mbps(
    attempts_per_second: float, body_bytes: float, overhead_fraction: float
) -> float:
    if min(attempts_per_second, body_bytes, overhead_fraction) < 0:
        raise ValueError("bandwidth inputs must be non-negative")
    return attempts_per_second * body_bytes * (1 + overhead_fraction) * 8 / 1_000_000


def mean_inflight(arrivals_per_second: float, mean_seconds_in_system: float) -> float:
    if min(arrivals_per_second, mean_seconds_in_system) < 0:
        raise ValueError("Little's Law inputs must be non-negative")
    return arrivals_per_second * mean_seconds_in_system


def upper_power_of_two(value: int) -> int:
    if value < 0:
        raise ValueError("value must be non-negative")
    if value <= 1:
        return 1
    return 1 << (value - 1).bit_length()


def estimates() -> dict[str, float | int]:
    events_per_day = 1_200_000
    status_reads_per_day = 12_000_000
    bytes_per_event = 25_000
    peak_factor = 6
    destinations_per_event = 6
    retention_days = 90
    replicas = 3
    index_metadata_factor = 1.2
    wire_overhead_fraction = 0.15
    mean_delivery_seconds = 0.3
    seconds_per_day = SECONDS_PER_DAY
    url_redirects_per_day = 10_000_000
    chat_daily_active_users = 500_000
    chat_messages_per_user_per_day = 20
    chat_recipients_per_message = 8
    chat_peak_factor = 6
    object_uploads_per_day = 100_000
    object_megabytes = 5
    object_retention_days = 30
    payment_transfers_per_day = 2_000_000
    payment_peak_factor = 8

    avg_ingest = average_rate(events_per_day)
    peak_ingest = peak_rate(avg_ingest, peak_factor)
    peak_deliveries = peak_ingest * destinations_per_event
    logical_retained = storage_bytes(events_per_day, bytes_per_event, retention_days)
    planning_storage = logical_retained * replicas * index_metadata_factor
    return {
        "average_ingest_qps": avg_ingest,
        "peak_ingest_qps": peak_ingest,
        "read_write_ratio": status_reads_per_day / events_per_day,
        "average_status_read_qps": average_rate(status_reads_per_day),
        "raw_storage_gb_per_day": storage_bytes(events_per_day, bytes_per_event, 1)
        / BYTES_PER_GB,
        "logical_retained_tb": logical_retained / BYTES_PER_TB,
        "planning_storage_tb": planning_storage / BYTES_PER_TB,
        "peak_delivery_qps": peak_deliveries,
        "peak_wire_egress_mbps": wire_mbps(
            peak_deliveries, bytes_per_event, wire_overhead_fraction
        ),
        "mean_inflight_deliveries": mean_inflight(
            peak_deliveries, mean_delivery_seconds
        ),
        "url_shortener_peak_redirect_qps": peak_rate(
            average_rate(url_redirects_per_day), 10
        ),
        "chat_peak_delivery_attempts": (
            chat_daily_active_users
            * chat_messages_per_user_per_day
            / seconds_per_day
            * chat_peak_factor
            * chat_recipients_per_message
        ),
        "object_storage_30d_logical_tb": storage_bytes(
            object_uploads_per_day,
            object_megabytes * 1_000_000,
            object_retention_days,
        )
        / BYTES_PER_TB,
        "payment_peak_transfer_tps": peak_rate(
            average_rate(payment_transfers_per_day), payment_peak_factor
        ),
        "power_of_two_upper_bound_bytes": upper_power_of_two(
            math.ceil(planning_storage)
        ),
    }


def main() -> None:
    result = estimates()
    print("scenario=relay")
    print(
        f"ingest average={result['average_ingest_qps']:.2f} events/s; peak={result['peak_ingest_qps']:.2f} events/s"
    )
    print(
        f"status ratio={result['read_write_ratio']:.1f} reads/write; average reads={result['average_status_read_qps']:.2f} reads/s"
    )
    print(
        f"storage raw={result['raw_storage_gb_per_day']:.2f} GB/day; 90d logical={result['logical_retained_tb']:.2f} TB; planning={result['planning_storage_tb']:.2f} TB"
    )
    print(
        f"delivery peak={result['peak_delivery_qps']:.2f} attempts/s; wire={result['peak_wire_egress_mbps']:.2f} Mbps"
    )
    print(f"mean in-flight={result['mean_inflight_deliveries']:.0f} requests")
    print(
        f"power-of-two upper bound={result['power_of_two_upper_bound_bytes']} bytes (2^{int(math.log2(result['power_of_two_upper_bound_bytes']))})"
    )
    print(
        f"scenario=url-shortener peak={result['url_shortener_peak_redirect_qps']:.2f} redirects/s"
    )
    print(
        f"scenario=chat peak={result['chat_peak_delivery_attempts']:.2f} delivery attempts/s"
    )
    print(
        f"scenario=object-storage retained={result['object_storage_30d_logical_tb']:.2f} TB logical for 30d"
    )
    print(
        f"scenario=payments peak={result['payment_peak_transfer_tps']:.2f} transfers/s"
    )


if __name__ == "__main__":
    main()
