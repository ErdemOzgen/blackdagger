"""Use an existing, digest-pinned runner in a unique network-disabled project."""

from pathlib import Path
import tempfile, os, secrets, subprocess, re, json, hashlib, sys

root = Path(__file__).resolve().parents[1]
image = os.environ.get("QA_IMAGE", "")
if not re.fullmatch(r"[a-z0-9._/-]+@sha256:[0-9a-f]{64}", image):
    sys.exit("BLOCKED_NO_PINNED_IMAGE")
endpoint = os.environ.get("DOCKER_HOST")
if not endpoint:
    endpoint = json.loads(subprocess.check_output(["docker", "context", "inspect"]))[0][
        "Endpoints"
    ]["docker"]["Host"]
if not endpoint.startswith("unix://"):
    sys.exit("BLOCKED_NONLOCAL_ENGINE")
binary = root / "blackdagger-linux"
archive = root.parent / "blackdagger-web-kit/dist/companion.zip"
if not binary.is_file() or not archive.is_file():
    sys.exit("BLOCKED_MISSING_INPUT")
run = str(secrets.randbelow(90000000) + 10000000)
folder = root.parent / "artifacts" / ("docker-" + run)
folder.mkdir(parents=True, mode=0o700)
uid, gid = os.getuid() or 65532, os.getgid() or 65532
if os.getuid() == 0:
    os.chown(folder, uid, gid)
env = dict(
    os.environ,
    QA_OUT=str(folder),
    QA_RUN="QA-" + run,
    QA_UID=str(uid),
    QA_GID=str(gid),
    DOCKER_HOST=endpoint,
)
env.pop("DOCKER_CONTEXT", None)
env.pop("CASES", None)
env.pop("PROBE", None)
base = ["docker", "compose", "-p", "bd-" + run, "-f", "compose.acceptance.yaml"]


def invoke(*args):
    return subprocess.run(base + list(args), env=env, cwd=root).returncode


result = 1
try:
    result = invoke("run", "--rm", "--no-deps", "--pull", "never", "acceptance")
finally:
    cleanup = invoke("down", "--volumes")
    (folder / "lane.json").write_text(
        json.dumps(
            {
                "run": "QA-" + run,
                "image": image,
                "exit": result,
                "cleanup": cleanup,
                "binary": hashlib.sha256(binary.read_bytes()).hexdigest(),
                "extension": hashlib.sha256(archive.read_bytes()).hexdigest(),
            }
        )
    )
sys.exit(result or cleanup)
