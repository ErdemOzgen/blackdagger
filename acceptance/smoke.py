"""Noninteractive management checks on a synthetic, non-personal profile."""

from pathlib import Path
import json, tempfile, subprocess, sys, unittest, socket, os, signal, queue, threading, urllib.request, http.cookiejar

binary = Path(sys.argv.pop(1)).resolve()


class Smoke(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.home = Path(temp.name)
        self.workspace = self.home / "Résumé Demo"
        self.args = [binary, "-data", self.workspace, "-no-browser", "-port", "0"]

    def check_cli(self, cmd, expected):
        result = subprocess.run(
            cmd, cwd=self.home, capture_output=True, stdin=subprocess.DEVNULL, timeout=5
        )
        self.assertEqual(result.returncode, expected)
        return result.stdout

    def test_R06(self):
        sample = json.loads(Path("plan/fixtures/reports.json").read_text())
        for i, doc in enumerate(
            [
                {"id": "B-00", "items": []},
                sample["baseline"],
                {"bad": 1},
                sample["current"],
            ]
        ):
            file = self.home / "report.json"
            file.write_text(json.dumps(doc))
            answer = self.check_cli([binary, "quality", file], i)
            self.assertEqual(len(answer.splitlines()), 1)
            self.assertEqual(json.loads(answer)["code"], i)

    def test_W01_U04(self):
        self.assertIn(b"3.0.0-local", self.check_cli([binary, "version"], 0))
        self.assertIn(b"UNSUPPORTED_EXECUTOR", self.check_cli([binary, "shell"], 2))
        for name, status, code in [("success", 0, "OK"), ("cycle", 2, "CYCLE")]:
            f = Path("plan/fixtures", name + ".yaml").resolve()
            data = json.loads(self.check_cli([*self.args, "validate", f], status))
            self.assertEqual(data["code"], code)
            self.assertFalse(self.workspace.exists())

    def test_W02_W04(self):
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            sock.listen()
            self.assertIn(
                b"PORT_UNAVAILABLE",
                self.check_cli([*self.args, "-port", str(sock.getsockname()[1])], 5),
            )
        for launch in range(2):
            flags = subprocess.CREATE_NEW_PROCESS_GROUP if os.name == "nt" else 0
            with subprocess.Popen(
                self.args, cwd=self.home, stdout=subprocess.PIPE, creationflags=flags
            ) as app:
                try:
                    line = queue.Queue()
                    threading.Thread(
                        target=lambda: line.put(app.stdout.readline().decode()),
                        daemon=True,
                    ).start()
                    url = line.get(timeout=60).strip().split()[-1]
                    self.assertTrue(url.startswith("http://127.0.0.1:"))
                    opener = urllib.request.build_opener(
                        urllib.request.ProxyHandler({}),
                        urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()),
                    )
                    self.assertIn(b"BlackDagger", opener.open(url, timeout=5).read())
                    self.assertTrue(
                        json.load(opener.open(url + "api/v2/health", timeout=5))[
                            "ready"
                        ]
                    )
                    self.assertIn(b"ALREADY_RUNNING", self.check_cli(self.args, 4))
                    self.assertIn(b"demo", self.check_cli([*self.args, "summary"], 0))
                    workspace = (self.workspace / "workspace.json").read_bytes()
                    if launch:
                        self.assertEqual(original, workspace)
                    original = workspace
                finally:
                    app.send_signal(
                        signal.CTRL_BREAK_EVENT if os.name == "nt" else signal.SIGTERM
                    )
                    app.wait(timeout=6)
            self.assertEqual(app.returncode, 0)
        bad = self.home / "invalid"
        bad.mkdir()
        (bad / "workspace.json").write_text("invalid")
        self.assertIn(
            b"WORKSPACE_UNAVAILABLE",
            self.check_cli([binary, "-data", bad, "-no-browser", "-port", "0"], 2),
        )
        self.assertEqual((self.workspace / "workspace.json").read_bytes(), original)


if __name__ == "__main__":
    unittest.main()
