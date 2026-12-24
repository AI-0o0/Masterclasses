"""Starter: implement the page reader using the acceptance criteria in Chapter 6."""
from collections.abc import Callable


class ReadError(Exception):
    """A safe error code suitable for a local operator log."""


def read_payments(fetch: Callable[[int], tuple[int, bytes]]) -> list[dict]:
    raise NotImplementedError
