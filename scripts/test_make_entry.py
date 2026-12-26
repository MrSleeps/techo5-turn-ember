import hashlib
import json
import tempfile
import unittest
from pathlib import Path

from make_entry import make_entry


class EntryTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.dist = Path(self.tmp.name)
        self.manifest = {
            "id": "techo5-turn-ember", "version": "0.1.0",
            "command": ["techo5-turn-ember"], "ports": [],
            "root": False, "memory_mb": 8, "api": 1,
            "capabilities": ["turn.style", "voice.events"],
        }
        self.write_manifest()
        for arch in ("arm", "arm64"):
            (self.dist / f"techo5-turn-ember-{arch}").write_bytes(arch.encode())

    def write_manifest(self):
        (self.dist / "addon.json").write_text(json.dumps(self.manifest), encoding="utf-8")

    def test_release_pins(self):
        entry = make_entry(self.dist)
        self.assertEqual(entry["id"], self.manifest["id"])
        v = entry["versions"][0]
        self.assertEqual(v["requires"], ["api1", "turn1", "voice1"])
        self.assertEqual(v["min_techo5"], {"dot": "v1.0.100"})
        for key in ("version", "ports", "root", "memory_mb", "api", "capabilities"):
            self.assertEqual(v[key], self.manifest[key])
        for name, pin in [
            ("addon.json", v["manifest"]),
            *[(f"techo5-turn-ember-{arch}", p) for arch, p in v["binaries"].items()],
        ]:
            data = (self.dist / name).read_bytes()
            self.assertEqual(pin["size"], len(data))
            self.assertEqual(pin["sha256"], hashlib.sha256(data).hexdigest())
            self.assertEqual(pin["url"], "https://github.com/MrSleeps/techo5-turn-ember/releases/download/v0.1.0/" + name)

    def test_local_origin_and_version(self):
        self.manifest["version"] = "0.2.0"
        self.write_manifest()
        v = make_entry(self.dist, base_url="http://192.168.1.20:8000/")["versions"][0]
        self.assertEqual(v["version"], "0.2.0")
        self.assertEqual(v["manifest"]["url"], "http://192.168.1.20:8000/addon.json")
        self.assertIn("/v0.2.0/", make_entry(self.dist)["versions"][0]["manifest"]["url"])

    def test_reject_root_or_new_capabilities(self):
        self.manifest["root"] = True
        self.write_manifest()
        with self.assertRaises(ValueError):
            make_entry(self.dist)
        self.manifest["root"] = False
        self.manifest["capabilities"].append("device.state")
        self.write_manifest()
        with self.assertRaises(ValueError):
            make_entry(self.dist)

    def test_fail_missing_or_empty_binary(self):
        path = self.dist / "techo5-turn-ember-arm"
        path.unlink()
        with self.assertRaises(FileNotFoundError):
            make_entry(self.dist)
        path.touch()
        with self.assertRaises(ValueError):
            make_entry(self.dist)

    def test_bad_base_url(self):
        for url in ("file:///tmp", "https://example.org/?secret=abc", "https://user:pass@example.org"):
            with self.subTest(url=url), self.assertRaises(ValueError):
                make_entry(self.dist, base_url=url)


if __name__ == "__main__":
    unittest.main()
