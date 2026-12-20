"""Black-box checks on the actual local management command and HTTP API."""

import http.client
import json
import queue
import signal
import socket
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from pathlib import Path
from urllib.parse import urlsplit

binary = Path(sys.argv.pop(1)).resolve()
fixtures = Path("plan/fixtures").resolve()


class Contracts(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.workspace = self.root / "workspace.json"
        self.launch()

    def launch(self, *, check_fallback=False):
        extra = [] if check_fallback else ["-no-browser"]
        app = subprocess.Popen(
            [binary, "-data", self.root, "-port", "0", "-base", "/qa/", *extra],
            cwd=self.root,
            stdout=subprocess.PIPE,
            stdin=subprocess.DEVNULL,
        )
        self.app = app
        self.addCleanup(self.stop, app)
        ready = queue.Queue()
        threading.Thread(
            target=lambda: ready.put(app.stdout.readline()), daemon=True
        ).start()
        first = ready.get(timeout=10).decode()
        self.assertRegex(
            first, r"^BlackDagger [\w.-]+ · http://127\.0\.0\.1:[0-9]+/qa/\s*$"
        )
        if check_fallback:
            self.assertEqual(
                app.stdout.readline().strip(),
                b"Open the local address above in your browser.",
            )
        url = urlsplit(first.split()[-1])
        self.assertEqual((url.hostname, url.path), ("127.0.0.1", "/qa/"))
        self.origin = "http://" + url.netloc
        self.port = url.port
        self.login()

    def test_W04_fallback(self):
        # Non-Windows builds explicitly return false from the browser adapter.
        self.assertIn(sys.platform, ("darwin", "linux"))
        self.stop(self.app)
        self.launch(check_fallback=True)
        self.assertTrue(self.request("health")["ready"])

    def stop(self, app):
        if app.poll() is None:
            app.send_signal(signal.SIGTERM)
            app.communicate(timeout=6)
        self.assertEqual(app.returncode, 0)

    def connect(self):
        return http.client.HTTPConnection("127.0.0.1", self.port, timeout=3)

    def login(self):
        c = self.connect()
        try:
            c.request("GET", "/qa/")
            r = c.getresponse()
            self.assertIn(b"BlackDagger", r.read())
            self.cookie = r.getheader("Set-Cookie").split(";")[0]
        finally:
            c.close()

    def request(self, route, payload=None, expected=200):
        c = self.connect()
        try:
            headers = {
                "Cookie": self.cookie,
                "Origin": self.origin,
                "Content-Type": "application/json",
            }
            c.request(
                "GET" if payload is None else "POST",
                "/qa/api/v2/" + route,
                None if payload is None else json.dumps(payload),
                headers,
            )
            r = c.getresponse()
            self.assertEqual(r.status, expected)
            return json.loads(r.read())
        finally:
            c.close()

    def test_K07_U01_U04_K14(self):
        definitions = self.root / "definitions"
        (definitions / "nested").mkdir(parents=True)
        source = (fixtures / "success.yaml").read_text()
        (definitions / "nested" / "data.yaml").write_text(source)
        filename = definitions / "editable.yaml"
        draft = "name: edited\nimports: [nested/data.yaml]\n"
        for text, code in [
            ((fixtures / "cycle.yaml").read_text(), "CYCLE"),
            ("name: edited\nimports: [../workspace.json]\n", "IMPORT"),
            (source.replace("name: count", "name: 'bad field'"), "FIELD"),
            (draft, "OK"),
        ]:
            filename.write_text(text)
            before = self.workspace.read_bytes()
            p = subprocess.run(
                [binary, "validate", filename],
                cwd=self.root,
                capture_output=True,
                timeout=5,
                stdin=subprocess.DEVNULL,
            )
            self.assertEqual(p.returncode, 0 if code == "OK" else 2)
            result = self.request("validate", {"yaml": text})["validation"]
            self.assertEqual(result["code"], code)
            self.assertEqual(result, json.loads(p.stdout))
            self.assertEqual(before, self.workspace.read_bytes())
            saved = self.request("save?workflowId=demo", {"yaml": text, "revision": 1})
            self.assertEqual(saved["validation"], result)
            if code != "OK":
                self.assertEqual(before, self.workspace.read_bytes())
        self.assertEqual(saved["revision"], 2)
        persisted = self.workspace.read_bytes()
        self.request("save?workflowId=demo", {"yaml": source, "revision": 1}, 409)
        self.stop(self.app)
        self.launch()
        self.assertEqual(self.request("definition?workflowId=demo")["yaml"], draft)
        self.assertEqual(persisted, self.workspace.read_bytes())
        self.assertFalse(self.request("history?workflowId=demo")["items"])

    def test_R04_interruption(self):
        before = self.workspace.read_bytes()
        with socket.create_connection(("127.0.0.1", self.port), timeout=3) as sock:
            request = (
                "POST /qa/api/v2/import HTTP/1.1\r\nHost: "
                + self.origin[7:]
                + "\r\nOrigin: "
                + self.origin
                + "\r\nCookie: "
                + self.cookie
                + "\r\nContent-Type: application/json\r\nContent-Length: 8192\r\n"
                'Connection: close\r\n\r\n{"report":'
            )
            sock.sendall(request.encode())
            sock.shutdown(socket.SHUT_WR)
            self.assertIn(b"400 Bad Request", sock.recv(256))
        self.assertEqual(self.workspace.read_bytes(), before)
        self.assertFalse(list(self.root.rglob(".stage-*")))
        self.assertTrue(self.request("health")["ready"])

    def test_U03_revoke(self):
        seq = self.request("events")["sequence"]
        self.assertEqual(self.request("events")["sequence"], seq)
        c = self.connect()
        self.addCleanup(c.close)
        c.request(
            "GET",
            "/qa/api/v2/events",
            headers={"Cookie": self.cookie, "Accept": "text/event-stream"},
        )
        stream = c.getresponse()
        self.assertEqual(stream.getheader("Content-Type"), "text/event-stream")

        def read_sequence():
            line = stream.readline()
            self.assertTrue(line.startswith(b"data: "))
            self.assertEqual(stream.readline(), b"\n")
            return json.loads(line[6:])["sequence"]

        self.assertEqual(read_sequence(), seq)
        for _ in range(2):
            self.request("start?workflowId=demo", {"revision": 1})
        observed = read_sequence()
        if observed == seq + 1:
            observed = read_sequence()
        self.assertEqual(observed, seq + 2)
        self.assertEqual(self.request("events")["sequence"], seq + 2)
        self.assertEqual(len(self.request("history?workflowId=demo")["items"]), 2)
        self.request("logout", {})
        self.assertEqual(stream.read(), b"")
        self.assertNotIn("sequence", self.request("events", expected=404))

    def test_A05_reconnect(self):
        samples = json.loads((fixtures / "reports.json").read_text())
        for key in ["baseline", "current"]:
            self.request("import", {"report": samples[key]})
        live = self.request("analyze", {"budget": 100})["task"]
        self.assertEqual(live["State"], "running")
        # No client is connected while the server advances the task.
        self.login()
        end = time.monotonic() + 8
        while time.monotonic() < end:
            done = self.request("analysis")["task"]
            if done["State"] == "completed":
                break
            time.sleep(0.1)
        self.assertEqual(done["State"], "completed")
        self.assertEqual(
            [n["ID"] for n in live["Nodes"]], [n["ID"] for n in done["Nodes"]]
        )
        self.assertEqual([n["Cost"] for n in done["Nodes"]], [20] * 3)
        self.stop(self.app)
        self.launch()
        self.assertEqual(done, self.request("analysis")["task"])
        self.request("steer", {"task": done["ID"], "op": "resume"}, 409)
        self.assertEqual(done, self.request("analysis")["task"])


if __name__ == "__main__":
    unittest.main()
