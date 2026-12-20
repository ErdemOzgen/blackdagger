"""Stage two local tags in one atomic catalog update. Never contact a registry."""

from pathlib import Path
import tempfile, json, os, re


def stage(path, version, digest, verify):
    if not re.fullmatch(r"[0-9]+[.][0-9]+[.][0-9]+", version) or not re.fullmatch(
        r"sha256:[0-9a-f]{64}", digest
    ):
        raise ValueError("INVALID_RELEASE")
    tags = {version: digest, "latest": digest}
    for tag in tags:
        verify(tag, digest)
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False, mode="w") as out:
        json.dump(tags, out)
        out.flush()
        os.fsync(out.fileno())
    try:
        os.replace(out.name, path)
    finally:
        Path(out.name).unlink(missing_ok=True)
