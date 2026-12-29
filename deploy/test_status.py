from datetime import datetime, timedelta, timezone
import json
from unittest.mock import patch
from check_status import check, healthy
import unittest


class Canary(unittest.TestCase):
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
