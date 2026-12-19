"""Inspect local scratch images and their sole process in unique offline containers."""

import hashlib
import io
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time

root = Path(__file__).resolve().parents[2]


def docker(*args, cwd=None, timeout=30):
    return subprocess.run(
        ["docker", *args], cwd=cwd, timeout=timeout, capture_output=True, check=True
    ).stdout


def require(result, code):
    if not result:
        raise ValueError(code)


def inspect_layers(image, folder, marker):
    saved = folder / "image.tar"
    docker("image", "save", "-o", str(saved), image, timeout=120)
    expected = {
        "blackdagger": "blackdagger-linux",
        "data/inventory.json": "inventory.json",
    }
    seen = set()
    with tarfile.open(saved) as archive:
        manifest = json.load(archive.extractfile("manifest.json"))
        require(len(manifest) == 1, "UNEXPECTED_IMAGES")
        layers = manifest[0]["Layers"]
        for path in layers:
            payload = archive.extractfile(path).read()
            with tarfile.open(fileobj=io.BytesIO(payload)) as layer:
                for m in layer:
                    if m.isdir():
                        continue
                    name = m.name.removeprefix("./")
                    require(
                        m.isfile() and name in expected and name not in seen,
                        "UNEXPECTED_ENTRY",
                    )
                    require(m.size <= 32 << 20, "UNEXPECTED_SIZE")
                    raw = layer.extractfile(m).read()
                    require(
                        marker not in raw and b"-----BEGIN PRIVATE KEY" not in raw,
                        "PRIVATE_LAYER",
                    )
                    require(
                        raw == (folder / expected[name]).read_bytes(), "IMAGE_DRIFT"
                    )
                    seen.add(name)
    require(seen == set(expected), "MISSING_FILES")
    return len(layers)


def seed(folder, layout):
    source = folder / "restore"
    base = ".blackdagger" if layout == "home" else ".local/share/blackdagger"
    cfg = base if layout == "home" else ".config/blackdagger"
    history = base + ("/data" if layout == "home" else "/history")
    mapping = dict(
        workflowId="demo",
        definition=cfg + "/dags/example.yaml",
        history=history,
        flag=base + "/suspend/example",
    )
    for path, body in {
        mapping["definition"]: (root / "plan/fixtures/success.yaml").read_text(),
        cfg + "/config.yaml": "port: 8080\n",
        history
        + "/one.dat": json.dumps(
            dict(RequestId="original", Status=4, StartedAt="2026-01-01T10:00:00Z")
        ),
        mapping["flag"]: "true",
        base + "/logs/example": "retained",
        "map.json": json.dumps([mapping]),
    }.items():
        target = source / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(body)
    return source


def hashes(directory):
    return {
        str(p.relative_to(directory)): hashlib.sha256(p.read_bytes()).hexdigest()
        for p in directory.rglob("*")
        if p.is_file()
    }


def exercise(repo, layout):
    with tempfile.TemporaryDirectory() as work:
        folder = Path(work)
        for f in ["Dockerfile", ".dockerignore", "inventory.json", "blackdagger-linux"]:
            shutil.copyfile(root / repo / f, folder / f)
        identity = "bd-test-" + secrets.token_hex(10)
        marker = secrets.token_hex(24).encode()
        for d in ["output", "work_dir", "scan_data"]:
            (folder / d).mkdir()
            (folder / d / "marker").write_bytes(marker)
        key = folder / "access.local"
        key.write_bytes(marker)
        key.chmod(0o444)
        tag = "local/" + identity + ":offline"
        docker(
            "build",
            "--no-cache",
            "--network=none",
            "--pull=false",
            "-t",
            tag,
            ".",
            cwd=folder,
            timeout=120,
        )
        try:
            image = json.loads(docker("image", "inspect", tag))[0]
            config = image["Config"]
            require(
                config["User"] == "65532:65532"
                and config["Entrypoint"][0] == "/blackdagger",
                "IMAGE_IDENTITY",
            )
            require(
                all(v.startswith("PATH=") for v in config.get("Env") or []), "IMAGE_ENV"
            )
            count = inspect_layers(tag, folder, marker)
            source = seed(folder, layout)
            original = hashes(source)
            prior = root / "artifacts/archive/linux-2.1/blackdagger-linux"
            previous_digest = os.environ.get("QA_PREVIOUS_SHA256", "")
            if os.environ.get("QA_PREVIOUS_LINUX"):
                prior = Path(os.environ["QA_PREVIOUS_LINUX"]).resolve()
            if not previous_digest:
                previous_digest = json.loads(
                    (
                        root / "artifacts/archive/QA-0200/release-manifest.json"
                    ).read_text()
                )["linuxSha256"]
            require(
                prior.is_file()
                and not prior.is_symlink()
                and hashlib.sha256(prior.read_bytes()).hexdigest() == previous_digest,
                "PRIOR_MISMATCH",
            )
            docker("volume", "create", identity)
            try:
                sandbox = [
                    "run",
                    "--rm",
                    "--pull=never",
                    "--network=none",
                    "--read-only",
                    "--cap-drop=ALL",
                    "--security-opt=no-new-privileges",
                    "--mount",
                    f"type=volume,source={identity},target=/data",
                ]
                docker(
                    *sandbox,
                    "--mount",
                    f"type=bind,source={source},target=/source,readonly",
                    "--entrypoint=/blackdagger",
                    tag,
                    "-data",
                    "/data",
                    "import-v1",
                    "/source",
                    "/source/map.json",
                )
                for i in range(2):
                    container = (
                        docker(
                            "create",
                            "--name",
                            identity,
                            "--pull=never",
                            "--network=none",
                            "--read-only",
                            "--cap-drop=ALL",
                            "--security-opt=no-new-privileges",
                            "--pids-limit=64",
                            "--memory=128m",
                            "--mount",
                            f"type=bind,source={key},target=/run/secrets/access,readonly",
                            "--mount",
                            f"type=volume,source={identity},target=/data",
                            tag,
                        )
                        .decode()
                        .strip()
                    )
                    try:
                        docker("start", container)
                        end = time.monotonic() + 15
                        while time.monotonic() < end:
                            if b"Press Ctrl+C" in docker("logs", container):
                                break
                            time.sleep(0.2)
                        else:
                            raise ValueError("NOT_READY")
                        processes = (
                            docker("top", container, "-eo", "pid,comm")
                            .decode()
                            .splitlines()[1:]
                        )
                        require(
                            [p.split()[-1] for p in processes] == ["blackdagger"],
                            "EXTRA_PROCESS",
                        )
                        docker("stop", "--time", "8", container)
                        require(
                            json.loads(docker("inspect", container))[0]["State"][
                                "ExitCode"
                            ]
                            == 0,
                            "SHUTDOWN",
                        )
                        copy = folder / ("copy-" + str(i))
                        docker("cp", container + ":/data/workspace.json", str(copy))
                        data = copy.read_bytes()
                        require(json.loads(data)["Schema"] == 2, "BAD_SCHEMA")
                        rows = json.loads(data)["Workflows"]
                        require(
                            len(rows) == 1
                            and rows[0]["Suspended"]
                            and rows[0]["YAML"]
                            == (root / "plan/fixtures/success.yaml").read_text()
                            and [h["ID"] for h in rows[0]["History"]] == ["original"],
                            "MIGRATION",
                        )
                        if i:
                            require(before == data, "VOLUME_DRIFT")
                        before = data
                    finally:
                        docker("rm", "-f", container)
                prior_summary = json.loads(
                    docker(
                        *sandbox,
                        "--mount",
                        f"type=bind,source={prior},target=/reader,readonly",
                        "--entrypoint=/reader",
                        tag,
                        "-data",
                        "/data",
                        "summary",
                    )
                )
                require(
                    len(prior_summary["items"]) == 1
                    and prior_summary["items"][0]["runId"] == "original"
                    and prior_summary["items"][0]["suspended"],
                    "PRIOR_READER",
                )
                require(original == hashes(source), "LEGACY_DRIFT")
            finally:
                docker("volume", "rm", identity)
            return dict(
                repo=repo,
                layout=layout,
                originalFiles=len(original),
                workspaceDigest=hashlib.sha256(before).hexdigest(),
                priorReaderSha256=previous_digest,
                platform="linux-" + image["Architecture"],
                image=image["Id"],
                layers=count,
                processes=1,
                starts=2,
                binarySha256=hashlib.sha256(
                    (folder / "blackdagger-linux").read_bytes()
                ).hexdigest(),
            )
        finally:
            docker("image", "rm", tag)


if __name__ == "__main__":
    results = []
    code = ""
    try:
        if os.environ.get("DOCKER_HOST"):
            endpoint = os.environ["DOCKER_HOST"]
        else:
            endpoint = json.loads(docker("context", "inspect"))[0]["Endpoints"][
                "docker"
            ]["Host"]
        require(endpoint.startswith("unix://"), "BLOCKED_NONLOCAL_ENGINE")
        os.environ.pop("DOCKER_CONTEXT", None)
        os.environ["DOCKER_HOST"] = endpoint
        os.environ.pop("BUILDX_BUILDER", None)
        docker("version", "--format", "{{.Server.Version}}", timeout=8)
        for repo in ["blackdagger", "blackcart"]:
            for layout in ("home", "xdg"):
                results.append(exercise(repo, layout))
    except (
        subprocess.CalledProcessError,
        subprocess.TimeoutExpired,
        FileNotFoundError,
    ) as e:
        if hasattr(e, "cmd"):
            print("Docker operation:", e.cmd[1], file=sys.stderr)
        code = (
            "BLOCKED_NO_DOCKER_ENGINE"
            if not results
            and (not hasattr(e, "cmd") or e.cmd[1] in ["version", "context"])
            else "DOCKER_COMMAND_FAILED"
        )
    except ValueError as e:
        code = str(e) if type(e) is ValueError else "INVALID_RESPONSE"
    record = dict(
        status="BLOCKED" if code.startswith("BLOCKED") else "FAIL" if code else "PASS",
        testId="G01_G07_K04_K09",
        failureCode=code,
        results=results,
    )
    print(json.dumps(record))
    sys.exit(2 if code.startswith("BLOCKED") else int(bool(code)))
