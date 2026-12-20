import json, tempfile, unittest, subprocess
from pathlib import Path
from local_tags import stage


class Distribution(unittest.TestCase):
    def test_G01_G07(self):
        c = json.loads(
            subprocess.check_output(["docker", "compose", "config", "--format", "json"])
        )
        self.assertEqual(list(c["services"]), ["management"])
        s = c["services"]["management"]
        self.assertEqual(
            [(p["host_ip"], p["published"]) for p in s["ports"]],
            [("127.0.0.1", "8080")],
        )
        self.assertFalse(
            any(s.get(k) for k in ("privileged", "pid", "network_mode", "environment"))
        )
        self.assertEqual([v["type"] for v in s["volumes"]], ["volume"])
        self.assertEqual(
            Path(".dockerignore").read_text().splitlines(),
            ["**", "!blackdagger-linux", "!inventory.json"],
        )
        self.assertTrue(Path("Dockerfile").read_text().startswith("FROM scratch"))

    def test_G08(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "tags"
            path.write_text("prior")

            def verify(tag, digest):
                if tag == "latest":
                    raise IOError()

            with self.assertRaises(IOError):
                stage(path, "1.0.0", "sha256:" + "a" * 64, verify)
            self.assertEqual(path.read_text(), "prior")
            stage(path, "1.0.0", "sha256:" + "b" * 64, lambda *a: None)
            self.assertEqual(
                list(json.loads(path.read_text()).values()), ["sha256:" + "b" * 64] * 2
            )

    def test_G08_default_make(self):
        import os, shutil

        with tempfile.TemporaryDirectory() as d:
            stub = Path(d) / "docker"
            marker = Path(d) / "writes"
            real = shutil.which("docker")
            self.assertTrue(real)
            stub.write_text(
                """#!/bin/sh
if [ "$1 $2" = "compose config" ]; then exec "$DOCKER_REAL" "$@"; fi
printf '%s' attempted >> "$WRITE_MARKER"
exit 4
"""
            )
            stub.chmod(0o700)
            env = dict(
                os.environ,
                PATH=d + os.pathsep + os.environ["PATH"],
                DOCKER_REAL=real,
                WRITE_MARKER=str(marker),
            )
            # Dry-run first to ensure the default target can never run a publisher.
            plan = subprocess.check_output(["make", "-n"], env=env, text=True)
            self.assertIn("unittest", plan)
            self.assertNotIn("--push", plan)
            if "G08_STUB" not in env:
                subprocess.run(
                    ["make"],
                    env=dict(env, G08_STUB="1"),
                    check=True,
                    capture_output=True,
                )
            self.assertFalse(marker.exists())
