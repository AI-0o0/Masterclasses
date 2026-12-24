"""Read Ledgerly training payments over a bounded local HTTP connection."""
import argparse
import http.client
import json
import os
import sys
from collections.abc import Callable


class ReadError(Exception):
    """A safe error code suitable for a local operator log."""


def read_payments(fetch: Callable[[int], tuple[int, bytes]]) -> list[dict]:
    """Read the version-one contract, returning rows only after a complete traversal."""
    seen = {}
    for page in range(1, 11):
        for _ in range(3):
            status, body = fetch(page)
            if status != 503:
                break
        if status != 200:
            raise ReadError(f"http_{status}")
        try:
            batch = json.loads(body)
        except (ValueError, UnicodeError):
            raise ReadError("invalid_json") from None
        if not isinstance(batch, dict) or batch.get("schema_version") != "v1":
            raise ReadError("unsupported_contract")
        items = batch.get("items")
        if not isinstance(items, list) or len(items) > 2 or "next_page" not in batch:
            raise ReadError("invalid_page")
        for row in items:
            if (not isinstance(row, dict)
                or any(not isinstance(row.get(k), str) or not row[k].strip()
                       for k in ("id", "invoice_id", "currency"))
                or type(row.get("amount_minor")) is not int):
                raise ReadError("invalid_row")
            key = row["id"]
            if key in seen and seen[key] != row:
                raise ReadError("conflicting_duplicate")
            seen[key] = row
        following = batch["next_page"]
        if following is None:
            return list(seen.values())
        if type(following) is not int or following != page + 1 or not items:
            raise ReadError("invalid_pagination")
    raise ReadError("page_limit")


def fetch_local(port: int, token: str, path: str) -> tuple[int, bytes]:
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
    try:
        conn.request("GET", path, headers={"Authorization": f"Bearer {token}"})
        response = conn.getresponse()
        body = response.read(16385) if response.status == 200 else b""
        if len(body) > 16384:
            raise ReadError("response_too_large")
        return response.status, body
    except (OSError, ValueError, http.client.HTTPException):
        raise ReadError("transport_failed") from None
    finally:
        conn.close()


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=8765)
    args = parser.parse_args()
    if not 1 <= args.port <= 65535:
        parser.error("port must be in 1..65535")
    token = os.environ.get("LEDGERLY_TOKEN", "training-token")
    try:
        status, body = fetch_local(args.port, token, "/health")
        if status != 200 or json.loads(body) != {"status": "ok"}:
            raise ReadError("health_failed")
        rows = read_payments(lambda page: fetch_local(args.port, token, f"/v1/payments?page={page}&page_size=2"))
    except (ReadError, ValueError) as error:
        reason = str(error) if isinstance(error, ReadError) else "invalid_health_json"
        print(json.dumps({"event": "payment_read_failed", "reason": reason}), file=sys.stderr)
        return 1
    print(json.dumps({"event": "payment_read_complete", "rows": len(rows)}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
