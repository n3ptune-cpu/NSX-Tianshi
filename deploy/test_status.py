from datetime import datetime, timedelta, timezone
import json
from unittest.mock import patch
from check_status import check, healthy
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
import watch_status


class Canary(unittest.TestCase):
    @patch("watch_status.HTTPSConnection")
    def test_watcher_embeds(self, connect):
        with TemporaryDirectory() as tmp, patch.dict("os.environ", CREDENTIALS_DIRECTORY=tmp):
            (Path(tmp) / "discord").write_text("https://discord.com/api/webhooks/123/fake_secret")
            conn = connect.return_value
            conn.getresponse.return_value.status = 200
            for event, color in [("warning", 0xef4444), ("recovery", 0x22c55e)]:
                self.assertTrue(watch_status.notify(event, "feed scheduler", 123))
                payload = json.loads(conn.request.call_args.args[2])
                self.assertNotIn("fake_secret", str(payload))
                self.assertEqual(payload["allowed_mentions"], {"parse": []})
                embed, = payload["embeds"]
                self.assertEqual(embed["color"], color)
                self.assertIn("Feed scheduler", embed["description"])
                self.assertEqual(embed["fields"][0]["value"], "<t:123:F> · <t:123:R>")
                self.assertEqual(embed["footer"]["text"], "Tianshi · Independent watcher")

    @patch("watch_status.notify", side_effect=[False, True, True])
    def test_delivery_retry_and_recovery(self, send):
        with TemporaryDirectory() as tmp:
            path = Path(tmp) / "feed.json"
            for now, ok in enumerate([False, True, False, False, True, True, True]):
                delivered = watch_status.record(path, "feed", ok, 2, now)
                self.assertEqual(delivered, now != 3)
            self.assertEqual(send.call_count, 3)
            self.assertEqual(send.call_args_list[0], send.call_args_list[1])
            self.assertIn("warning", send.call_args_list[0].args[0])
            self.assertIn("recovery", send.call_args_list[2].args[0])

    @patch("watch_status.notify", return_value=True)
    def test_missing_runs(self, send):
        with TemporaryDirectory() as tmp, patch.dict("os.environ", STATE_DIRECTORY=tmp):
            path = Path(tmp) / "feed.json"
            watch_status.save(path, {"last": 100})
            for now in [249, 250, 310, 370]:
                if now == 370:
                    watch_status.save(path, {"last": 369})
                with patch("watch_status.time.time", return_value=now):
                    self.assertTrue(watch_status.run("watchdog"))
            self.assertEqual(send.call_count, 2)

    @patch("check_status.HTTPSConnection")
    @patch("check_status.datetime", wraps=datetime)
    def test_publisher_stops_and_recovers(self, clock, connect):
        start = datetime(2026, 1, 1, tzinfo=timezone.utc)
        response = connect.return_value.getresponse.return_value
        response.status = 200
        row = dict(name="Web", group="Public", state="up")
        # A stopped publisher leaves the last successful HTTP response readable.
        for elapsed, published, expected in [
            (0, 0, True), (60, 0, True), (120, 0, False),
            (180, 0, False), (240, 235, True),
        ]:
            with self.subTest(elapsed=elapsed):
                clock.now.return_value = start + timedelta(seconds=elapsed)
                stamp = start + timedelta(seconds=published)
                response.read.return_value = json.dumps({
                    "generated_at": stamp.isoformat(), "services": [row],
                }).encode()
                self.assertEqual(check("https://status.invalid/status.json", "Public", "Web"), expected)
        self.assertEqual(connect.return_value.close.call_count, 5)

    def test_feed(self):
        now = datetime.now(timezone.utc)
        row = dict(name="Web", group="Public", state="up")
        for age, expected in [(0, True), (119, True), (120, False), (-60, False)]:
            data = dict(generated_at=(now - timedelta(seconds=age)).isoformat(), services=[row])
            self.assertEqual(healthy(data, "Public", "Web", now), expected)
        for rows in [[], [row, row], [dict(row, state="unknown")], [dict(row, group="Other")]]:
            self.assertFalse(healthy(dict(generated_at=now.isoformat(), services=rows), "Public", "Web", now))


if __name__ == "__main__":
    unittest.main()
