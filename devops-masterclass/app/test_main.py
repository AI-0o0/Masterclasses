import os

import pytest
from fastapi.testclient import TestClient

os.environ.setdefault("DATABASE_URL", "postgresql://notes:test-only@localhost:5432/notes")

from main import app


class FakeConnection:
    def __enter__(self):
        return self

    def __exit__(self, *args):
        return False

    def execute(self, query, params=None):
        return self

    def fetchall(self):
        return []

    def fetchone(self):
        return (1, "test")


@pytest.fixture
def client(monkeypatch):
    monkeypatch.setattr("main.psycopg.connect", lambda *args, **kwargs: FakeConnection())
    with TestClient(app) as test_client:
        yield test_client


def test_empty_note_is_rejected(client):
    response = client.post("/notes", json={"text": ""})
    assert response.status_code == 422


def test_health_contract(client, monkeypatch):
    assert client.get("/health").json() == {"status": "ok"}
