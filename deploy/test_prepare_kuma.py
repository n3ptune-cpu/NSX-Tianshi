import hashlib
from pathlib import Path
import tempfile
import unittest
from prepare_kuma import main, destination_review


class Review(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.out = self.root / 'out'
        self.files = {
            'pages': '1\tDemo\t1\n2\tEmpty\t0',
            'groups': '1\t3\tApps\n2\t4\tSpare',
            'monitors': '1\tParent\tgroup\tNULL\tNULL\t60\t0\t0\t0\n2\t<img src=x>\tkeyword\tNULL\tNULL\t60\t0\t1\t3',
            'monitor-settings': '1\tgroup\t0\t60\t0\t60\t5\tnone\treview\t0\t0\t0\t-\t0\t0\t0\n2\tkeyword\t1\t60\t0\t60\t5\thttps\tGET\t1\t1\t0\t-\t0\t0\t0',
            'web-targets': '2\thttps\tprivate.invalid\t443\t1'
        }

    def write(self):
        with (self.root/'SHA256SUMS').open('w') as f:
            for name, content in self.files.items():
                data = content.encode()
                (self.root/(name+'.tsv')).write_bytes(data)
                print(hashlib.sha256(data).hexdigest(), name+'.tsv', sep='  ', file=f)

    def test_preview(self):
        self.write()
        main(self.root, self.out)
        html = (self.out/'preview.html').read_text()
        for value in ('Empty · 0', 'Unassigned · 1', '&lt;img', 'Review original URL', 'TLS checks disabled', 'Inverted result', 'Re-enter keyword'):
            self.assertIn(value, html)
        self.assertNotIn('<img', html)
        for path in self.out.iterdir():
            self.assertNotIn('private.invalid', path.read_text())
        self.assertRaises(FileExistsError, main, self.root, self.out)

    def add_tree(self):
        self.files["groups"] += "\n1\t8\tCore\\n"
        for i, parent, page, group, kind, name in (
            (3, 0, 0, 0, "group", "EXCLUDED parent"),
            (4, 3, 2, 4, "ping", "EXCLUDED check"),
            (5, 3, 0, 0, "port", "EXCLUDED child"),
            (6, 1, 1, 8, "group", "Branch"),
            (7, 6, 0, 0, "ping", "Private ping"),
            (8, 6, 1, 8, "dns", "Zone"),
        ):
            self.files["monitors"] += f"\n{i}\t{name}\t{kind}\tprivate.invalid\t53\t60\t0\t{page}\t{group}"
            self.files["monitor-settings"] += f"\n{i}\t{kind}\t{parent}\t60\t0\t60\t5\tnone\treview\t1\t0\t0\tA\t0\t0\t0"
        self.write()

    def test_scoped(self):
        import json
        self.add_tree()
        main(self.root, self.out, ["1:1"])
        for path in self.out.iterdir():
            for text in ("EXCLUDED", "Empty", "Spare", "private.invalid"):
                self.assertNotIn(text, path.read_text())
        result = json.loads((self.out/"draft.json").read_text())
        entries = {item["id"]: item for item in result["entries"]}
        self.assertEqual(set(entries), {"1", "2", "6", "7", "8"})
        self.assertTrue(all(r["paused"] and not r["published"] and not r["approved"]
                            for r in entries.values()))
        self.assertEqual(entries["7"]["parents"], ["6", "1"])
        self.assertEqual(entries["7"]["flags"], ["Unassigned · hold"])
        self.assertIn("DNS A needs A-record support", entries["8"]["flags"])
        self.assertEqual(result["display_groups"][1]["name"], "Core")
        self.assertFalse(result["pages"][0]["enabled"])
        self.assertFalse(result["pages"][0]["alerts"])
        html = (self.out / "preview.html").read_text()
        self.assertIn("Parent / Branch</div><div>2 direct · 2 total", html)
        self.assertIn("Parent</div><div>1 direct · 3 total", html)
        self.assertIn("1 unassigned", html)

    def test_mixed_ownership(self):
        self.add_tree()
        for scopes in (["1:3"], ["1:6"], ["1:1", "2:1"], ["2:999"], []):
            self.assertRaises(ValueError, main, self.root, self.out, scopes)
            self.assertFalse(self.out.exists())
        main(self.root, self.out, ["1:1", "2:3"])
        self.assertIn("EXCLUDED child", (self.out/"preview.html").read_text())

    def test_private_candidates(self):
        import json
        self.add_tree()
        self.files["monitors"] = self.files["monitors"].replace("keyword", "http")
        self.files["monitor-settings"] = self.files["monitor-settings"].replace("keyword", "http").replace("GET\t1\t1", "GET\t0\t0")
        self.files["web-targets"] = "2\thttps\tweb.invalid\t443\t0"
        self.write()
        main(self.root, self.out, ["1:1"])
        digest = hashlib.sha256((self.out/"draft.json").read_bytes()).hexdigest()
        dest = self.root/"private"
        def run(holds=(), sha=digest):
            return destination_review(self.root, dest, ["1:1"], holds, sha)
        self.assertRaises(ValueError, run, [], "0"*64)
        self.assertRaises(ValueError, run, ["4"])
        for unsafe in ("user:secret@web.invalid", "web.invalid/path", "fe80::1%eth0"):
            self.files["web-targets"] = f"2\thttps\t{unsafe}\t443\t0"
            self.write()
            self.assertRaises(ValueError, run)
        self.assertFalse(dest.exists())
        self.files["web-targets"] = "2\thttps\tweb.invalid\t443\t0"
        self.write()
        self.assertEqual(run(), {"names": 2, "held": 1, "http": 1, "dns": 1})
        items = json.loads((dest/"destinations.json").read_text())["candidates"]
        self.assertEqual([x["id"] for x in items], ["kuma-check-2", "kuma-check-8"])
        self.assertTrue(all(not x["approved"] and x["pin"] is None for x in items))
        self.assertIsNone(items[0]["path"])
        self.assertIsNone(items[1]["resolver"])
        self.assertRaises(FileExistsError, run)
        dest = self.root/"held"
        self.assertEqual(run(["2"]), {"held": 2, "names": 1, "dns": 1})

    def test_invalid(self):
        for parent in ('1', '2', '99'):
            self.files['monitor-settings'] = self.files['monitor-settings'].replace('group\t0', 'group\t'+parent)
            self.write()
            self.assertRaises(ValueError, main, self.root, self.out)
            self.files['monitor-settings'] = self.files['monitor-settings'].replace('group\t'+parent, 'group\t0')
        self.write()
        (self.root/'pages.tsv').write_text('tampered')
        self.assertRaises(ValueError, main, self.root, self.out)
        self.assertFalse(self.out.exists())


if __name__ == '__main__':
    unittest.main()
