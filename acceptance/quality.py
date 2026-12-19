"""Test clean and deliberately invalid local inputs. No provider, network or registry calls."""

from pathlib import Path
import tempfile, subprocess, unittest, json, os, hashlib
import build


class Quality(unittest.TestCase):
    def test_K08_schema(self):
        good = json.loads((build.ROOT / "inventory.json").read_text())

        def valid(it):
            return (
                set(it) == {"schema", "components"}
                and type(it["schema"]) is int
                and it["schema"] == 1
                and isinstance(it["components"], list)
            )

        self.assertTrue(valid(good))
        self.assertFalse(valid(dict(good, schema="one")))

    def test_K08_package(self):
        self.assertEqual(build.assets(), json.loads(build.LOCK.read_text()))
        saved = build.WEB
        try:
            with tempfile.TemporaryDirectory() as d:
                build.WEB = Path(d)
                (build.WEB / "manifest.json").write_text('["missing.js"]')
                with self.assertRaises(ValueError):
                    build.assets()
        finally:
            build.WEB = saved

    def test_K08_policy(self):
        def allowed(text):
            return "contents: read" in text and all(
                s not in text
                for s in [
                    "write-all",
                    ": write",
                    "--push",
                    "secrets.",
                    "continue-on-error: true",
                ]
            )

        ci = (build.ROOT / ".github/workflows/ci.yaml").read_text()
        self.assertTrue(allowed(ci))
        self.assertFalse(allowed(ci + "\n  packages: write"))

    def run_go(self, tool, source):
        with tempfile.TemporaryDirectory() as where:
            p = Path(where) / "sample.go"
            p.write_text(source)
            return subprocess.run(
                ["go", tool, p.name],
                cwd=where,
                env=dict(os.environ, GOWORK="off", GOPROXY="off", GOTOOLCHAIN="local"),
                capture_output=True,
            ).returncode

    def test_K08_lint(self):
        base = 'package sample\nimport "fmt"\nfunc sample(){fmt.Printf("%d",1)}\n'
        self.assertEqual(self.run_go("vet", base), 0)
        self.assertNotEqual(self.run_go("vet", base.replace("%d", "%s")), 0)

    def test_K08_type(self):
        base = "package sample\nvar Count int = 1\n"
        self.assertEqual(self.run_go("build", base), 0)
        self.assertNotEqual(self.run_go("build", base.replace("= 1", '= "a"')), 0)


if __name__ == "__main__":
    unittest.main(verbosity=2)
