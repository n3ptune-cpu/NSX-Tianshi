"""Independent status check for an external scheduler. Python 3.11+."""
from datetime import datetime, timezone
from http.client import HTTPSConnection, HTTPException
import json
import sys
from urllib.parse import urlsplit


def healthy(feed, group, name, now):
    if not isinstance(feed, dict) or not isinstance(feed.get("services"), list):
        return False
    try:
        age = (now - datetime.fromisoformat(feed["generated_at"])).total_seconds()
    except (ValueError, KeyError, TypeError, OverflowError):
        return False
    matches = [r for r in feed["services"] if isinstance(r, dict)
               and r.get("group") == group and r.get("name") == name]
    return -5 <= age < 120 and len(matches) == 1 and matches[0].get("state") == "up"


def check(url, group, name):
    parts = urlsplit(url)
    if (parts.scheme != "https" or not parts.hostname or parts.port not in (443, None)
            or parts.username is not None or parts.query or parts.fragment
            or not parts.path.endswith("/status.json") or not group or not name):
        return False
    conn = HTTPSConnection(parts.hostname, timeout=8)
    try:
        conn.request("GET", parts.path, headers={"Cache-Control": "no-cache"})
        response = conn.getresponse()
        if response.status != 200:
            return False
        limit = 4 * 1024 * 1024
        raw = response.read(limit + 1)
        return len(raw) <= limit and healthy(json.loads(raw), group, name, datetime.now(timezone.utc))
    finally:
        conn.close()


if __name__ == "__main__":
    try:
        if len(sys.argv) == 4 and check(*sys.argv[1:]):
            sys.exit(0)
    except (HTTPException, OSError, ValueError, RecursionError):
        pass
    sys.exit("Status check failed. Verify the feed timestamp and canary.")
