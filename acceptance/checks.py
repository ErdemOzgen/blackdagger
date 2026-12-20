"""Sanitized check records. Run from the common root after building both commands."""

import json, re, os, subprocess, sys, time, pathlib, shlex
from pathlib import Path

artifacts = Path("artifacts")
artifacts.mkdir(exist_ok=True)
suites = []


def check(suite, cwd, command, kind="unittest"):
    start = time.monotonic()
    p = subprocess.run(
        shlex.split(command), cwd=cwd, capture_output=True, text=True, timeout=240
    )
    log = p.stdout + "\n" + p.stderr
    records = []
    if kind == "go":
        for line in p.stdout.splitlines():
            if not line.startswith("{"):
                continue
            row = json.loads(line)
            if row.get("Test") and row["Action"] in ["pass", "fail", "skip"]:
                records.append(
                    dict(
                        caseId=row["Package"].split("/")[-1] + "/" + row["Test"],
                        elapsedMs=round(row.get("Elapsed", 0) * 1000),
                        status=row["Action"].upper(),
                    )
                )
    elif kind == "node":
        records = [
            dict(caseId=n, status="PASS" if not failed else "FAIL")
            for failed, n in re.findall(r"^(not )?ok \d+ - (.+)$", log, re.M)
        ]
        if not re.search(r"^# skipped 0$", log, re.M):
            records = []
    elif kind == "probe":
        records = [
            dict(caseId=n, status=state)
            for n, state in re.findall(
                r"^(TestCache\w+) (PASS|SKIP|FAIL|NOT_RUN)", log, re.M
            )
        ]
    elif kind == "command":
        records = [dict(caseId=suite, status="PASS" if p.returncode == 0 else "FAIL")]
    else:
        records = [
            dict(caseId=n, status="PASS" if state == "ok" else "FAIL")
            for n, state in re.findall(r"^(test\w+) \(.+?\) \.\.\. (\w+)", log, re.M)
        ]
    ok = (
        p.returncode == 0
        and bool(records)
        and all(r["status"] == "PASS" for r in records)
    )
    status = "PASS" if ok else "FAIL"
    suites.append(
        dict(
            suite=suite,
            cwd=cwd,
            command=command,
            elapsedMs=round(1000 * (time.monotonic() - start)),
            exit=p.returncode,
            status=status,
            failureCode="" if ok else "CHECK_FAILED_OR_EMPTY",
            cases=records,
        )
    )
    print(suite, status, len(records), flush=True)
    if not ok:
        print("failed cases", [r["caseId"] for r in records if r["status"] != "PASS"])
    (artifacts / "checks.json").write_text(json.dumps(suites, indent=2) + "\n")


check("plan", ".", 'python3 -B -m unittest discover -s plan/tests -p "test_*.py" -v')
check("cache", ".", "python3 -B plan/tests/check_cache.py", "probe")
check("restore", "blackdagger", "python3 -B acceptance/restore.py -v")
check(
    "go-race",
    "blackdagger",
    "go test -json -count=1 -race ./cmd/management ./internal/atomicfile ./internal/management ./internal/persistence/filecache ./internal/persistence/jsondb ./internal/frontend/middleware ./internal/config",
    "go",
)
check(
    "scheduler",
    "blackdagger",
    "go test -json -race -count=1 ./internal/scheduler -run 'Test(K15WallTime|Scheduler)$'",
    "go",
)
check(
    "delivery",
    "blackdagger",
    "go test -json -race -count=1 ./internal/logforward -run TestAsyncSink",
    "go",
)
check("v1", "blackdagger", "go test -json -count=1 ./internal/client", "go")
check(
    "vet",
    "blackdagger",
    "go vet ./internal/management ./cmd/management ./internal/atomicfile ./internal/persistence/filecache ./internal/persistence/jsondb ./internal/frontend/middleware ./internal/frontend/server",
    "command",
)
check(
    "startup",
    ".",
    "python3 -B blackdagger/acceptance/startup.py blackdagger/bin/blackdagger -v",
)
check(
    "management-smoke",
    ".",
    "python3 -B blackdagger/acceptance/smoke.py blackdagger/bin/management -v",
)
check("quality", "blackdagger", "python3 -B acceptance/quality.py")
check(
    "contracts",
    ".",
    "python3 -B blackdagger/acceptance/contracts.py blackdagger/bin/management -v",
)
check("release", ".", "python3 -B blackdagger/acceptance/release.py")
check("management-ui", "blackdagger/ui", "npm test", "node")
check("companion", "blackdagger-web-kit", "npm test", "node")
check("governance", "blackdagger-github-infra", "python3 -B -m unittest -v")
for repo in ["blackcart", "blackdagger"]:
    check(repo, repo, "make")
for f in [
    "plan/compose.yaml",
    "blackdagger/compose.acceptance.yaml",
    "blackcart/docker-compose-kali.yml",
    "blackcart/docker-compose-tls.yml",
    "blackcart/docker-compose-defectdojo.yml",
]:
    check(f, ".", "docker compose -f " + f + " config --quiet", "command")
check(
    "preflight",
    ".",
    "python3 -B plan/tools/verify_candidate.py artifacts/windows-amd64",
    "command",
)
for stage in range(5):
    check(
        "evidence-S" + str(stage),
        ".",
        "python3 -B plan/tools/evidence.py check artifacts/evidence/"
        + sys.argv[1]
        + "/S"
        + str(stage),
        "command",
    )
check("continuity", ".", "python3 -B blackdagger/acceptance/continuity.py " + sys.argv[1])
results = [
    r
    for s in suites
    for r in s["cases"]
    if r["caseId"].startswith("management/TestA07") and r["caseId"].count("/") == 2
]
(artifacts / "assistant-evaluation.json").write_text(
    json.dumps(results, indent=2) + "\n"
)
sys.exit(int(len(results) != 40 or any(s["status"] != "PASS" for s in suites)))
