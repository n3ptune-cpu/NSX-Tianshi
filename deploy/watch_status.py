"""Independent one-shot feed check or missed-run check. No Tianshi credentials."""
from http.client import HTTPSConnection, HTTPException
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time


def save(path, state):
    tmp = path.with_suffix(".tmp")
    tmp.write_text(json.dumps(state))
    tmp.replace(path)


def notify(event, label, observed):
    hook = (Path(os.environ["CREDENTIALS_DIRECTORY"]) / "discord").read_text().strip()
    match = re.fullmatch(r"https://discord\.com(/api/webhooks/[0-9]+/[A-Za-z0-9._-]+)", hook)
    if not match:
        raise ValueError("Invalid Discord webhook format")
    conn = HTTPSConnection("discord.com", timeout=6)
    try:
        warning = event == "warning"
        embed = {
            "title": "🔴 Warning" if warning else "🟢 Recovered",
            "color": 0xef4444 if warning else 0x22c55e,
            "description": f"**{label.capitalize()}** is {'failing' if warning else 'healthy again'}.",
            "fields": [{"name": "Observed", "value": f"<t:{observed}:F> · <t:{observed}:R>"}],
            "footer": {"text": "Tianshi · Independent watcher"},
        }
        body = json.dumps({"embeds": [embed], "allowed_mentions": {"parse": []}})
        conn.request("POST", match[1] + "?wait=true", body, {"Content-Type": "application/json"})
        return conn.getresponse().status in (200, 204)
    finally:
        conn.close()


def record(path, label, ok, threshold, now):
    state = json.loads(path.read_text()) if path.exists() else {}
    state["last"] = now
    state["failures"] = 0 if ok else min(threshold, state.get("failures", 0) + 1)
    if state["failures"] >= threshold and not state.get("open"):
        state.update(open=True, pending=True, since=now)
    save(path, state)
    if state.get("pending"):
        if not notify("warning", label, state["since"]):
            return False
        state["pending"] = False
        save(path, state)
    elif ok and state.get("open"):
        if not notify("recovery", label, now):
            return False
        state["open"] = False
        save(path, state)
    return True


def run(mode):
    directory = Path(os.environ["STATE_DIRECTORY"])
    feed = directory / "feed.json"
    if mode == "watchdog":
        now = int(time.time())
        try:
            last = int(json.loads(feed.read_text())["last"])
        except (OSError, KeyError, TypeError, ValueError):
            last = 0
        return record(directory / "watchdog.json", "feed scheduler", 0 <= now-last < 150, 1, now)
    if mode != "feed":
        raise ValueError("Unknown mode")
    args = [sys.executable, "-I", str(Path(__file__).with_name("check_status.py")),
            os.environ["FEED_URL"], os.environ["CANARY_GROUP"], os.environ["CANARY_NAME"]]
    try:
        ok = subprocess.run(args, timeout=15, stderr=subprocess.DEVNULL).returncode == 0
    except subprocess.TimeoutExpired:
        ok = False
    print("Canary healthy" if ok else "Canary failed")
    return record(feed, "status feed or canary", ok, 2, int(time.time()))


if __name__ == "__main__":
    try:
        if run(sys.argv[1]):
            sys.exit(0)
    except (OSError, HTTPException, ValueError, KeyError, TypeError):
        pass
    sys.exit("Check configuration, state and Discord connectivity.")
