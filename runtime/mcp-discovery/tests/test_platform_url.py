"""Checks for the FragAI discovery runtime's platform URL selection."""

from obot_mcp.config import Config


def test_platform_url_setting(monkeypatch):
    monkeypatch.delenv("FRAGAI_URL", raising=False)
    monkeypatch.setenv("OBOT_URL", "http://pinned-platform:8080/")
    assert Config().obot_server_url == "http://pinned-platform:8080"

    monkeypatch.setenv("FRAGAI_URL", "http://fragai:8080/")
    assert Config().obot_server_url == "http://fragai:8080"
