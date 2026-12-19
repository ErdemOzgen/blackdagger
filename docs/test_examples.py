"""Run the English guide's examples with the local management binary."""

import http.client
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import unittest

from check_docs import DOCS, blocks

BINARY = DOCS.parent / "bin" / ("management.exe" if os.name == "nt" else "management")


def example(topic):
    [text] = blocks(topic, "json")
    return json.loads(text)


class Examples(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)

    def cli(self, *args, status=0):
        proc = subprocess.run([BINARY, *args], cwd=self.root, capture_output=True,
                              text=True, timeout=10)
        self.assertEqual(proc.returncode, status, proc.stdout)
        return proc.stdout.strip()

    def test_actions(self):
        [workflow] = blocks("blackdagger-yamls", "yaml")
        (self.root / "example.yaml").write_text(workflow, encoding="utf-8")
        check = json.loads(self.cli("validate", "example.yaml"))
        self.assertEqual(check["code"], "OK")
        self.assertEqual([s["action"] for s in check["steps"]],
                         ["log.write", "human.task", "artifact.write"])

    def test_quality(self):
        baseline, current = blocks("review", "json")
        for code, (data, decision) in enumerate([
            ('{"id":"A-1","items":[]}', "pass"), (baseline, "fail"),
            ("{", "invalid"), (current, "incomplete"),
        ]):
            with self.subTest(decision=decision):
                (self.root / "report.json").write_text(data, encoding="utf-8")
                result = self.cli("quality", "report.json", status=code)
                self.assertEqual(json.loads(result), {"code": code, "decision": decision})

    def test_snapshot(self):
        [mapping] = example("storage")
        (self.root / "map.json").write_text(json.dumps([mapping]), encoding="utf-8")
        history = self.root / "snapshot/data/example"
        history.mkdir(parents=True)
        [records] = blocks("storage", "text")
        (history / "one.dat").write_text(records, encoding="utf-8")
        marker = self.root / "snapshot/suspend/example.suspend"
        marker.parent.mkdir()
        marker.touch()
        args = ("-data", "New Workspace", "import-v1", "snapshot", "map.json")
        self.assertEqual(self.cli(*args), "IMPORTED")
        self.assertEqual(self.cli(*args, status=2), "IMPORT_REJECTED")
        [item] = json.loads(self.cli("-data", "New Workspace", "summary"))["items"]
        self.assertEqual((item["workflowId"], item["runId"], item["state"], item["suspended"]),
                         ("w-1", "run-1", "succeeded", True))

    def test_recoverable_fields(self):
        [mapping] = example("storage")
        snapshot = self.root / "snapshot"
        history = snapshot / mapping["history"]
        history.mkdir(parents=True)
        [definition] = blocks("blackdagger-yamls", "yaml")
        mapping["definition"] = "review.yaml"
        (snapshot / mapping["definition"]).write_text(definition, encoding="utf-8")
        (self.root / "map.json").write_text(json.dumps([mapping]), encoding="utf-8")
        for i, status in enumerate([1, 3, 2, 4]):
            record = {"RequestID": f"item-{status}", "Status": status,
                      "StartedAt": f"2026-01-02T03:04:0{5-i}Z",
                      "Output": ["ignored-output"], "Attempt": 7, "Parent": "ignored-parent"}
            (history / f"{i}.dat").write_text(json.dumps(record), encoding="utf-8")

        def contents():
            return {p: p.read_bytes() for p in snapshot.rglob("*") if p.is_file()}

        original = contents()
        args = ("import-v1", "snapshot", "map.json")
        self.assertEqual(self.cli("-data", "new", *args), "IMPORTED")
        self.assertEqual(contents(), original)
        ws = json.loads((self.root / "new/workspace.json").read_text(encoding="utf-8"))
        [wf] = ws["Workflows"]
        self.assertEqual((wf["Project"], wf["YAML"], wf["Suspended"]), ("Alpha", definition, False))
        self.assertEqual([r["State"] for r in wf["History"]],
                         ["succeeded", "failed", "cancelled", "running"])
        for r in wf["History"]:
            self.assertEqual((r["Revision"], r["Attempt"], r["Parent"]), (1, 1, ""))
            for k in ("Trace", "Snapshot", "Output", "Artifacts"):
                self.assertFalse(r.get(k))
        [item] = json.loads(self.cli("-data", "new", "summary"))["items"]
        self.assertEqual((item["runId"], item["state"], item["lastKnownState"]),
                         ("item-1", "unknown", "running"))
        (history / "duplicate.dat").write_bytes((history / "0.dat").read_bytes())
        self.assertEqual(self.cli("-data", "other", *args, status=2), "IMPORT_REJECTED")
        self.assertFalse((self.root / "other/workspace.json").exists())

    def test_local_api(self):
        data = self.root / "Demo Workspace"
        data.mkdir()
        (data / "sources.json").write_text(json.dumps(example("github-infra")), encoding="utf-8")
        inventory = example("blackcart")
        (data / "inventory.json").write_text(json.dumps(inventory), encoding="utf-8")
        (data / "sample.package").write_bytes(b"a")
        args = [BINARY, "-data", data, "-no-browser", "-base", "/local/", "-port", "0"]
        with subprocess.Popen(args, cwd=self.root, text=True, stdout=subprocess.PIPE) as proc:
            try:
                line = proc.stdout.readline()
                address = re.search(r"http://127\.0\.0\.1:(\d+)/local/", line)
                self.assertIsNotNone(address, line)
                port = int(address[1])
                conn = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
                try:
                    self.check_workspace(conn, port, inventory)
                finally:
                    conn.close()
            finally:
                proc.terminate()
                try:
                    proc.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    raise

    def check_workspace(self, conn, port, inventory):
        conn.request("GET", "/local/")
        landing = conn.getresponse()
        self.assertEqual(landing.status, 200)
        cookie = landing.getheader("Set-Cookie").split(";", 1)[0]
        landing.read()

        def api(route, body=None):
            headers = {"Cookie": cookie}
            if body is None:
                conn.request("GET", "/local/api/v2/" + route, headers=headers)
            else:
                headers.update({"Origin": f"http://127.0.0.1:{port}", "Content-Type": "application/json"})
                conn.request("POST", "/local/api/v2/" + route, json.dumps(body), headers)
            response = conn.getresponse()
            self.assertEqual(response.status, 200, route)
            return json.loads(response.read())

        self.assertTrue(api("health")["ready"])
        self.assertEqual(api("workflows?limit=10"), example("api"))
        system = api("system")
        self.assertEqual(len(system["actions"]), 16)
        signals = api("sources")["sources"]
        self.assertEqual((signals["artifact"], signals["delivery"], signals["apiReady"]),
                         ("expired", "degraded", True))
        [package] = api("inventory")["items"]
        match = system["platform"] == inventory["components"][0]["platform"]
        self.assertEqual(package["State"], "verified" if match else "incompatible")
        for report in blocks("review", "json"):
            api("import", {"report": json.loads(report)})
        self.assertEqual(api("reports")["comparison"], {
            "Baseline": "B-01", "Current": "C-01", "Partial": True, "New": ["F-03"],
            "Continuing": ["F-02"], "Unresolved": ["F-01"], "Closed": [],
        })
        template = next(t for t in api("library")["templates"] if t["id"] == "response-times")
        created = api("create", {"template": template["id"], "digest": template["sha256"]})
        query = "?workflowId=" + created["workflowId"]
        item = api("start" + query, {"revision": 1})["item"]
        self.assertEqual(item["state"], "succeeded")
        result = api("output" + query + "&runId=" + item["runId"])
        self.assertEqual(result["lines"], ["count = 6", "minimum = 73", "maximum = 112"])


if __name__ == "__main__":
    unittest.main()
