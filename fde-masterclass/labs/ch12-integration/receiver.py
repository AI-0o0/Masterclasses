"""Offline webhook and complete-file validators for Chapter 12."""
import hashlib
import hmac
import json
from pathlib import Path


def sign(secret: bytes, timestamp: int, body: bytes) -> str:
    message = str(timestamp).encode("ascii") + b"." + body
    return hmac.new(secret, message, hashlib.sha256).hexdigest()


def accept_event(*, secret: bytes, timestamp: int, now: int, body: bytes,
                 signature: str, seen: set[str], tolerance_seconds: int = 300) -> str:
    if abs(now - timestamp) > tolerance_seconds:
        return "stale"
    expected = sign(secret, timestamp, body)
    if not hmac.compare_digest(expected, signature):
        return "invalid-signature"
    try:
        event = json.loads(body)
        event_id = event["event_id"]
    except (ValueError, KeyError, TypeError):
        return "invalid-event"
    if not isinstance(event_id, str) or not event_id:
        return "invalid-event"
    if event_id in seen:
        return "duplicate"
    seen.add(event_id)
    return "accepted"


def accept_file(content: bytes, manifest: dict) -> tuple[str, list[str]]:
    if manifest.get("complete") is not True:
        return "incomplete", []
    if hashlib.sha256(content).hexdigest() != manifest.get("sha256"):
        return "digest-mismatch", []
    rows = content.decode("utf-8").splitlines()
    if len(rows) != manifest.get("row_count"):
        return "row-count-mismatch", []
    return "accepted", rows


def main() -> None:
    secret = b"synthetic-training-key"
    body = b'{"event_id":"evt-sample-1","type":"payment.updated"}'
    timestamp = 1_000
    seen: set[str] = set()
    outcome = accept_event(secret=secret, timestamp=timestamp, now=timestamp,
                           body=body, signature=sign(secret, timestamp, body), seen=seen)
    duplicate = accept_event(secret=secret, timestamp=timestamp, now=timestamp,
                             body=body, signature=sign(secret, timestamp, body), seen=seen)
    content = b"payment_id,amount_minor\npay-sample,1250\n"
    manifest = {"complete": True, "sha256": hashlib.sha256(content).hexdigest(),
                "row_count": 2}
    file_status, rows = accept_file(content, manifest)
    print(f"Webhook demo: first={outcome}, replay={duplicate}")
    print(f"File demo: status={file_status}, rows={len(rows)}")


if __name__ == "__main__":
    main()
