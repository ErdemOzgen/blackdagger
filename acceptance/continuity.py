"""Verify the integrated run across packaged, browser and client evidence."""

from copy import deepcopy
from pathlib import Path
import hashlib
import json
import re
import sys
import unittest

ART = Path("artifacts")
STEPS = """
AuthenticatedReady Overview History SecondAttempt ReviewedTemplates CategoryFilter
CopyWithoutExecution TemplateOutput RunIdentity NoCodeOnLoad CodexCommand ClaudeCommand
PrefixPreserved UserIssuedCode CodeConsumed WebKitMatches WebKitOpensSameRun
ReturnToConnections RealMCPToolSet MCPMatchesAndDeniesExecution CLIAndMCPReadOnly
RevokeClearsWebKit IndependentMCP OptionalBlackcartAbsent OfflineSourceMetadata
ImportB-01 ImportC-01 EvidenceToDraft HumanEvidenceReview RestartKeepsWorkAndPairAlias
RestartHistory RestartSameResult LocalOnly
""".split()
CAPTURES = """
overview history retry attempt library editor output companion claude connections-compact
connected linked-status revoked review-source restored
""".split()
# A report with the right case IDs can still be missing checks inside a case.
MINIMUM_CHECKS = [4, 20, 21, 4, 3, 4, 5, 5, 4, 3, 4, 5, 5, 5, 5, 6, 8, 3, 4, 4, 4]
TOOLS = {"get_health", "list_workflows", "list_run_history", "get_run_summary"}


def read(path):
    return json.loads(path.read_text())


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def verify_trace(result, digest):
    if (
        result["status"] != "PASS"
        or result["failed"] != 0
        or result["passed"] != len(STEPS)
        or result["candidateSha256"] != digest
        or [c["id"] for c in result["assertions"]] != STEPS
        or not all(c["ok"] is True for c in result["assertions"])
    ):
        raise ValueError("INCOMPLETE_TRACE")
    ref = result["observation"]
    if (
        not ref["runId"]
        or not ref["workflowId"]
        or ref["state"] != "succeeded"
        or ref["projectId"] != "Alpha"
        or ref["revision"] != 1
        or ref["attempt"] != 1
        or ref["source"] != "history"
    ):
        raise ValueError("INVALID_RESULT")
    if result["channels"] != {
        "api": ref,
        "mcp": ref,
        "cli": ref,
        "webKit": {k: ref[k] for k in ("workflowId", "runId", "state")},
    }:
        raise ValueError("CHANNEL_MISMATCH")


class Continuity(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.root = ART / "evidence" / run
        cls.trace = read(cls.root / "supplement/result.json")
        cls.digest = sha(cls.root / "builds.json")
        cls.release = read(ART / "release-manifest.json")

    def test_workspace(self):
        verify_trace(self.trace, self.digest)

    def test_omission_rejected(self):
        for index in range(len(STEPS)):
            bad = deepcopy(self.trace)
            del bad["assertions"][index]
            bad["passed"] = len(bad["assertions"])
            with self.assertRaisesRegex(ValueError, "INCOMPLETE_TRACE"):
                verify_trace(bad, self.digest)

    def test_wrong_run_rejected(self):
        for channel in ("api", "webKit", "mcp", "cli"):
            bad = deepcopy(self.trace)
            bad["channels"][channel]["runId"] = "different"
            with self.assertRaisesRegex(ValueError, "CHANNEL_MISMATCH"):
                verify_trace(bad, self.digest)

    def test_build_identity(self):
        lane = read(self.root / "docker-lane.json")
        build = read(self.root / "builds.json")
        execution = read(self.root / "execution.json")
        self.assertEqual((lane["run"], lane["exit"], lane["cleanup"]), (run, 0, 0))
        self.assertIs(execution["probe"], False)
        self.assertEqual(execution["digest"], self.digest)
        for key, source, target in [
            ("binary", "host", "linuxSha256"),
            ("extension", "extension", "companionSha256"),
        ]:
            self.assertEqual(build[source], lane[key])
            self.assertEqual(lane[key], self.release[target])

    def test_workflow_coverage(self):
        recorded = read(self.root / "assertions.json")
        self.assertEqual(set(recorded), {f"FLOW-{i:02d}" for i in range(1, 22)})
        start = 1
        for stage, stop in enumerate([2, 6, 11, 18, 21]):
            report = read(self.root / f"S{stage}/run.json")
            self.assertEqual(report["candidateSha256"], self.digest)
            self.assertEqual(
                set(report["cases"]), {f"FLOW-{i:02d}" for i in range(start, stop + 1)}
            )
            for case, outcome in report["cases"].items():
                entries = recorded[case]["assertions"]
                self.assertGreaterEqual(
                    len(entries), MINIMUM_CHECKS[int(case[-2:]) - 1], case
                )
                self.assertEqual(recorded[case]["status"], "PASS")
                self.assertEqual(
                    outcome, dict(status="PASS", passed=len(entries), failed=0)
                )
                self.assertTrue(all(x["ok"] is True for x in entries))
                self.assertEqual(
                    (entries[0]["id"], entries[-1]["id"]),
                    ("AuthenticatedReady", "LocalOnly"),
                )
            start = stop + 1

    def test_supplement_review(self):
        registry = read(ART / "supplement-review.json")
        self.assertIs(registry["reviewed"], True)
        files = [self.root / "supplement" / (name + ".png") for name in CAPTURES]
        files += [ART / "classic" / name for name in ("dashboard.png", "list.png")]
        self.assertTrue(all(p.is_file() and not p.is_symlink() for p in files))
        self.assertEqual(
            {str(p.relative_to(ART)): sha(p) for p in files}, registry["images"]
        )

    def test_workspace_layout(self):
        folder = ART / "comparison"
        result = read(folder / "result.json")
        self.assertEqual(result["status"], "PASS")
        self.assertEqual(
            result["builds"],
            {
                "blackdagger": sha(Path("blackdagger/bin/blackdagger")),
                "management": self.release["hostSha256"],
            },
        )
        self.assertEqual(
            read(folder / "review.json"),
            {"reviewed": True, "resultSha256": sha(folder / "result.json")},
        )
        self.assertEqual(
            set(result["captures"]),
            {
                "classic",
                "management",
                "dags",
                "connections",
                "classic-mobile",
                "management-mobile",
                "classic-compact",
                "management-compact",
            },
        )
        for name, digest in result["captures"].items():
            image = folder / (name + ".png")
            self.assertFalse(image.is_symlink())
            self.assertEqual(sha(image), digest)
        checks = result["comparisons"]
        self.assertEqual(len(checks), 25)
        selectors = {
            ".brand",
            ".bar",
            ".bd-side",
            "h1",
            ".stats",
            ".breakdown",
            ".lookup",
            ".list > a:first-of-type",
        }
        for width in (1400, 860, 390):
            self.assertIn(f"KeyboardEnglishFilterBack-{width}", result["cases"])
            self.assertEqual(
                {row["selector"] for row in checks if row["width"] == width},
                selectors | ({"nav a[aria-current]"} if width == 1400 else set()),
            )
        for row in checks:
            if row["selector"] not in (".bar", ".bd-side"):
                self.assertRegex(row["pixel"], r"^[0-9a-f]{64}$")
        self.assertTrue(
            {"CatalogIdentity", "OpenSameWorkflow", "DistinctActions", "LocalOnly"}
            <= set(result["cases"])
        )

    def test_clients(self):
        clients = read(ART / "mcp-clients.json")
        self.assertEqual(clients["sha256"], self.release["hostSha256"])
        checks = {x["name"]: x for x in clients["clients"]}
        self.assertEqual(set(checks), {"codex", "claude"})
        for client in checks.values():
            self.assertEqual(client["status"], "PASS")
            self.assertTrue(
                {"workspace-unchanged", "registration", "four-tools"}
                <= set(client["checks"])
            )
        self.assertTrue(TOOLS <= set(checks["codex"]["checks"]))
        self.assertIn("connected", checks["claude"]["checks"])
        self.assertEqual(set(checks["claude"]["discovered"]), TOOLS)

    def test_user_interfaces(self):
        classic = read(ART / "classic.json")
        self.assertEqual(classic["sha256"], sha(Path("blackdagger/bin/blackdagger")))
        self.assertEqual(classic["status"], "PASS")
        self.assertTrue(
            {
                "AllPages",
                "SharedTheme",
                "OverviewPagination",
                "OverviewFilter",
                "TimelineLink",
                "IdleCount",
                "VisibleNavigation",
                "CompactLayout",
                "LocalOnly",
            }
            <= set(classic["cases"])
        )
        nav = read(ART / "navigation.json")
        self.assertEqual(nav["sha256"], self.release["hostSha256"])
        self.assertTrue(all(c["status"] == "PASS" for c in nav["cases"]))
        self.assertIn("Connections_narrow_keyboard", {c["id"] for c in nav["cases"]})


if __name__ == "__main__":
    run = sys.argv.pop(1)
    if not re.fullmatch(r"QA-\d+", run):
        raise SystemExit("INVALID_RUN")
    unittest.main(verbosity=2)
