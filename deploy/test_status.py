from datetime import datetime, timedelta, timezone
from check_status import healthy
import unittest


class Canary(unittest.TestCase):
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
