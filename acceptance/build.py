"""Build management from an empty local stage. Never publish or reuse generated UI assets."""

import csv, hashlib, json, os, pathlib, shutil, subprocess, sys, tempfile, time
from pathlib import Path
from datetime import datetime, timezone

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT.parent / "artifacts" / "windows-amd64"
PLAN = ROOT.parent / "plan"
WEB = ROOT / "internal/management/web"
LOCK = ROOT / "internal/management/web.lock.json"
RELEASE = "3.0.0-local"
PIN = "go1.27.5"
DIST_MODULE = "blackdagger.local/blackdagger"
GO = ["go", "build", "-trimpath", "-buildvcs=false", "-mod=readonly", "-ldflags=-s -w"]


def digest(file):
    return hashlib.sha256(file.read_bytes()).hexdigest()


def dump(path, data):
    path.write_text(json.dumps(data, sort_keys=True, indent=2) + "\n")


def assets():
    names = json.loads((WEB / "manifest.json").read_text()) + ["manifest.json"]
    if sorted(names) != sorted(p.name for p in WEB.iterdir()):
        raise ValueError("ASSET_COUNT")
    if any((WEB / n).is_symlink() or not (WEB / n).stat().st_size for n in names):
        raise ValueError("ASSET_INVALID")
    return {n: digest(WEB / n) for n in names}


def execute(args, cwd, env):
    return subprocess.check_output(args, cwd=cwd, env=env, text=True)


def main():
    mode = sys.argv[1]
    if mode == "lock":
        dump(LOCK, assets())
        return
    if mode not in ("windows", "host", "linux"):
        raise ValueError("TARGET")
    if assets() != json.loads(LOCK.read_text()):
        raise ValueError("ASSET_DRIFT")
    env = dict(
        os.environ,
        GOTELEMETRY="off",
        GOTOOLCHAIN="local",
        GOPROXY="off",
        GOWORK="off",
        CGO_ENABLED="0",
    )
    if execute(["go", "env", "GOVERSION"], ROOT, env).strip() != PIN:
        raise ValueError("GO_PIN")
    if mode == "windows" and OUT.exists():
        raise ValueError("FRESH_OUTPUT_REQUIRED")
    with tempfile.TemporaryDirectory() as work:
        stage = Path(work)
        for f in ("go.mod", "go.sum"):
            shutil.copyfile(ROOT / f, stage / f)
        for d in (
            "internal/atomicfile",
            "internal/gottyview",
            "internal/management",
            "cmd/management",
            "internal/persistence/filecache",
        ):
            shutil.copytree(ROOT / d, stage / d)
        files = {
            str(f.relative_to(stage)): digest(f)
            for f in sorted(stage.rglob("*"))
            if f.is_file()
        }
        if mode == "host":
            (ROOT / "bin").mkdir(exist_ok=True)
            execute(
                GO + ["-o", str(ROOT / "bin/blackdagger"), "./cmd/management"],
                stage,
                env,
            )
            shutil.copyfile(ROOT / "bin/blackdagger", ROOT / "bin/management")
            os.chmod(ROOT / "bin/management", 0o755)
            return
        # A public repository namespace may contain a personal handle. Change only
        # the module declaration and matching imports in disposable release builds.
        original = (stage / "go.mod").read_text().split()[1]
        for src in [stage / "go.mod", *stage.rglob("*.go")]:
            content = src.read_text()
            content = content.replace(
                "module " + original + "\n", "module " + DIST_MODULE + "\n"
            )
            content = content.replace('"' + original + "/", '"' + DIST_MODULE + "/")
            src.write_text(content)
        if mode == "linux":
            execute(
                GO + ["-o", str(ROOT / "blackdagger-linux"), "./cmd/management"],
                stage,
                dict(env, GOOS="linux", GOARCH=os.environ.get("GOARCH", "amd64")),
            )
            return
        host = execute(["go", "env", "GOOS", "GOARCH"], stage, env).splitlines()
        records = []
        packages = [
            "./internal/atomicfile",
            "./internal/gottyview",
            "./internal/management",
            "./internal/persistence/filecache",
            "./cmd/management",
        ]
        tests = execute(["go", "test", "-json", "-count=1", *packages], stage, env)
        for line in tests.splitlines():
            row = json.loads(line)
            if "Test" not in row or row["Action"] not in ("pass", "skip", "fail"):
                continue
            records.append(
                dict(
                    platform="-".join(host),
                    executionClass="HOST_TEST",
                    suite=row["Package"].split("/")[-1],
                    caseId=row["Test"],
                    elapsedMs=round(row["Elapsed"] * 1000),
                    status=row["Action"].upper(),
                    failureCode="" if row["Action"] == "pass" else "TEST_INCOMPLETE",
                )
            )
        if not records or any(r["status"] != "PASS" for r in records):
            raise ValueError("HOST_TEST")
        if not any(r["caseId"] == "TestW03Embedded" for r in records):
            raise ValueError("NO_ASSET_TEST")
        win = dict(env, GOOS="windows", GOARCH="amd64")
        for package in packages:
            name = package[2:].replace("/", "-")
            file = stage / (name + ".test.exe")
            begin = time.monotonic()
            execute(
                [
                    "go",
                    "test",
                    "-mod=readonly",
                    "-trimpath",
                    "-c",
                    "-o",
                    str(file),
                    package,
                ],
                stage,
                win,
            )
            if not file.stat().st_size:
                raise ValueError("NO_TEST")
            if (
                package == "./internal/management"
                and b"TestWindowsW02" not in file.read_bytes()
            ):
                raise ValueError("WINDOWS_TEST_MISSING")
            records.append(
                dict(
                    platform="windows-amd64",
                    executionClass="CROSS_COMPILE",
                    suite=name,
                    caseId=name,
                    status="COMPILED_ONLY",
                    elapsedMs=round(1000 * (time.monotonic() - begin)),
                    failureCode="",
                )
            )
        for test in [
            "TestWindowsW02",
            "version",
            "embedded",
            "health",
            "writable",
            "single-instance",
            "denied",
            "conflict",
            "shutdown",
            "restart",
            "history",
            "egress",
            "orphan",
        ]:
            records.append(
                dict(
                    platform="windows-amd64",
                    executionClass="NATIVE_AUTOMATION",
                    suite="smoke",
                    caseId=test,
                    status="BLOCKED",
                    elapsedMs=0,
                    failureCode="BLOCKED_NO_WINDOWS_RUNNER",
                )
            )
        candidate = stage / "blackdagger.exe"
        execute(GO + ["-o", str(candidate), "./cmd/management"], stage, win)
        info = execute(["go", "version", "-m", str(candidate)], stage, env)
        module = (stage / "go.mod").read_text().split()[1]
        if not all(
            x in info
            for x in (
                "path\t" + module + "/cmd/management",
                "mod\t" + module + "\t",
                "GOOS=windows",
                "GOARCH=amd64",
                PIN,
                "-trimpath=true",
            )
        ):
            raise ValueError("WRONG_BINARY")
        data = candidate.read_bytes()
        for value in [
            original,
            original.split("/")[-2],
            str(ROOT),
            str(stage),
            str(Path.home()),
            os.environ.get("USER", ""),
            "-----BEGIN PRIVATE KEY-----",
            "-----BEGIN RSA PRIVATE KEY-----",
            "/Users/",
            "C:\\Users\\",
        ]:
            if len(value) > 4 and (
                value.encode() in data or value.encode("utf-16le") in data
            ):
                raise ValueError("PRIVACY_CHECK")
        sha = digest(candidate)
        OUT.mkdir(parents=True)
        shutil.copyfile(candidate, OUT / candidate.name)
        (OUT / "blackdagger.exe.sha256").write_text(sha + "  blackdagger.exe\n")
        execute(
            [sys.executable, "-B", str(PLAN / "tools/verify_candidate.py"), str(OUT)],
            ROOT,
            env,
        )
        if digest(OUT / candidate.name) != sha:
            raise ValueError("COPY")
        dump(OUT / "automated-results.json", records)
        dump(OUT.parent / "candidate-source.json", files)
        revision = execute(["git", "rev-parse", "HEAD"], ROOT, env).strip()
        dump(
            OUT / "build-report.json",
            dict(
                sourceRevision=revision,
                sourceState="LOCAL_CHANGES",
                sourceManifestSha256=digest(OUT.parent / "candidate-source.json"),
                releaseVersion=RELEASE,
                target="windows-amd64",
                entryPoint="cmd/management",
                distributionModule=DIST_MODULE,
                toolchain=PIN,
                uiManifestSha256=digest(LOCK),
                exeSha256=sha,
                exeBytes=len(data),
                signing="UNSIGNED_TEST_ONLY",
                hostTests="PASS",
                crossCompilation="COMPILED_ONLY",
                nativeAutomation="BLOCKED_NO_WINDOWS_RUNNER",
                manualAcceptance="PENDING_OWNER",
                metadataCheck="PASS",
                staticPreflight="PASS",
                builtUTC=datetime.now(timezone.utc).isoformat(),
            ),
        )
        (OUT / "windows-owner.csv").write_text(
            (PLAN / "windows-owner.csv").read_text().replace("PENDING_DIGEST", sha)
        )
        (OUT / "README.txt").write_text(
            """BlackDagger 3.0.0-local (Unified Binary) / Windows 11 x64
UNSIGNED_TEST_ONLY. NATIVE_AUTOMATION_BLOCKED. PENDING_OWNER. No public promotion.
Check the checksum and local security policy before launch. Stop if blocked.
Use a clean synthetic profile offline. Only blackdagger.exe is needed.
Zero-config all-in-one launch: run `.\\blackdagger.exe start-all` to automatically
initialize the workspace, starter blackdagger.yaml, 0600 credentials, System Terminal
(dedicated admin role), HTTP MCP (17 scoped tools with human review), and client configs.
Or double-click blackdagger.exe to open the local demo directly. If browser launch fails,
open the printed loopback address. Open demo, Editor, Validate, then Start for the two-step
calculation. Use the same browser session for history and diagnostics.
Ctrl+C exits. Restart to verify persistence. A second instance returns 4.
Use -data "Demo Workspace" for a separate disposable workspace, -config for a custom
blackdagger.yaml, and -port for a fixed port. For reset, stop the application and choose
a new empty workspace. Keep any earlier synthetic data separate for rollback.
Library offers 30 offline examples across Default, Cart and DevSecOps collections (10 each).
Response times shows six samples, minimum 73 and maximum 112.
Try Library > Change approval (or New review workflow), Start, add a decision note,
then Approve. Inspect Step details, zoomable graph, and YAML. Open Wiki to save workflow
or folder-organized project runbooks, and Terminal to run workflow commands.
System Terminal uses the built-in read-only GoTTY stream with dedicated admin session
controls and sanitized audit records. No operating system shell or external telemetry.
Use windows-owner.csv only for this exact digest. Record actual observations.
Capture only synthetic action and outcome panels, then the batch results.
Exclude personal paths, address bars, secrets and desktop images.
"""
        )
        print("CANDIDATE_DELIVERED", sha, "COMPILED_ONLY", "BLOCKED_NO_WINDOWS_RUNNER")


if __name__ == "__main__":
    main()
