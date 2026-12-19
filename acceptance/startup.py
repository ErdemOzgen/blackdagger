"""Run against the built v1 CLI, with no inherited application configuration."""

import os, socket, subprocess, sys, tempfile, time, unittest, http.client, json, hashlib
from pathlib import Path

binary = Path(sys.argv.pop(1)).resolve()


class Startup(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        (self.root / "dags").mkdir()
        self.sock = socket.socket()
        self.addCleanup(self.sock.close)
        self.sock.bind(("127.0.0.1", 0))
        self.sock.listen()
        self.port = self.sock.getsockname()[1]

    def run_app(self, *args, auth=None):
        env = {"HOME": str(self.root), "BLACKDAGGER_HOME": str(self.root)}
        if auth:
            env.update(BLACKDAGGER_IS_AUTHTOKEN="true", BLACKDAGGER_AUTHTOKEN=auth)
        p = subprocess.Popen(
            [binary, "start-all", "--port", str(self.port), *args],
            cwd=self.root,
            env=env,
            start_new_session=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
        )

        def stop():
            if p.poll() is None:
                p.kill()
            p.communicate()

        self.addCleanup(stop)
        return p

    def test_G06_conflict(self):
        p = self.run_app()
        out = p.communicate(timeout=5)[0]
        self.assertNotEqual(p.returncode, 0)
        self.assertFalse(b"Scheduler initialization" in out or b"Serving" in out)
        with self.assertRaises(ProcessLookupError):
            os.killpg(p.pid, 0)

    def test_K14_template(self):
        source = self.root / "sample.yaml"
        sample = Path("plan/fixtures/success.yaml").read_bytes()
        trusted = hashlib.sha256(sample).hexdigest()
        target = self.root / "definitions" / (trusted + ".yaml")

        def attempt(expected):
            p = subprocess.run(
                [binary, "import-template", source, trusted, self.root],
                timeout=5,
                env={"HOME": str(self.root), "BLACKDAGGER_HOME": str(self.root)},
                cwd=self.root,
                capture_output=True,
                stdin=subprocess.DEVNULL,
            )
            self.assertEqual(p.returncode == 0, expected)

        source.write_bytes(sample + b"\n")
        attempt(False)
        self.assertFalse(target.exists())
        source.write_bytes(sample)
        attempt(True)
        self.assertEqual(target.read_bytes(), sample)
        edited = sample.replace(b"qa-summary", b"edited")
        target.write_bytes(edited)
        attempt(False)
        self.assertEqual(target.read_bytes(), edited)
        self.assertEqual(list(target.parent.iterdir()), [target])

    def test_G02_help(self):
        for cmd in ["server", "start-all"]:
            help_text = subprocess.check_output(
                [binary, cmd, "--help"],
                cwd=self.root,
                timeout=5,
                env={"HOME": str(self.root), "BLACKDAGGER_HOME": str(self.root)},
            )
            description = next(
                line for line in help_text.splitlines() if b"--host " in line
            )
            self.assertIn(b"127.0.0.1", description)
            self.assertIn(b"authentication", description)

    def test_G02_external(self):
        self.sock.close()
        p = self.run_app("--host", "0.0.0.0")
        out = p.communicate(timeout=5)[0]
        self.assertNotEqual(p.returncode, 0)
        self.assertIn(b"authentication", out)

    def request(self, p, origin, token=None):
        end = time.monotonic() + 5
        while True:
            c = http.client.HTTPConnection("127.0.0.1", self.port, timeout=2)
            try:
                headers = {"Origin": origin}
                if token:
                    headers["Authorization"] = "Bearer " + token
                c.request("GET", "/api/v1/dags", headers=headers)
                r = c.getresponse()
                self.body = r.read()
                return r.status, r.getheader("Access-Control-Allow-Origin")
            except ConnectionRefusedError:
                if time.monotonic() > end or p.poll() != None:
                    self.fail("startup")
                time.sleep(0.04)
            finally:
                c.close()

    def test_K05_v1(self):
        self.sock.close()
        p = self.run_app()
        origin = "http://127.0.0.1:" + str(self.port)
        self.assertEqual(self.request(p, origin), (200, origin))
        payload = json.loads(self.body)
        self.assertEqual(set(payload), {"DAGs", "Errors", "PageCount", "HasError"})
        self.assertFalse(payload["HasError"])
        self.assertFalse(payload["DAGs"])
        self.assertIsInstance(payload["PageCount"], int)
        p.terminate()
        p.communicate(timeout=5)

    def test_G02_G06_origins_shutdown(self):
        self.sock.close()
        p = self.run_app()
        origin = "http://127.0.0.1:" + str(self.port)
        self.assertEqual(self.request(p, origin), (200, origin))
        self.assertEqual(self.request(p, "http://foreign.invalid"), (403, None))
        p.terminate()
        out = p.communicate(timeout=5)[0]
        self.assertEqual(p.returncode, 0)
        self.assertIn(b"127.0.0.1", out)
        with self.assertRaises(ProcessLookupError):
            os.killpg(p.pid, 0)
        with socket.socket() as check:
            self.assertNotEqual(check.connect_ex(("127.0.0.1", self.port)), 0)

    def test_G11_rotation(self):
        self.sock.close()
        origin = "http://127.0.0.1:" + str(self.port)
        backup = self.root / "backup"
        backup.write_text("name: restored\nsteps: []")
        old = self.run_app(auth="retired-fixture")
        self.assertEqual(self.request(old, origin, "retired-fixture")[0], 200)
        old.terminate()
        old.communicate(timeout=5)
        for restored in (False, True):
            if restored:
                (self.root / "dags" / "restored.yaml").write_bytes(backup.read_bytes())
            p = self.run_app(auth="new-fixture")
            self.assertEqual(self.request(p, origin, "retired-fixture")[0], 401)
            self.assertEqual(self.request(p, origin, "new-fixture")[0], 200)
            p.terminate()
            p.communicate(timeout=5)


if __name__ == "__main__":
    unittest.main()
