"""Package an already tested local illustrated guide and verify every file."""

import argparse
import hashlib
import json
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

from check_docs import verify_site


def package(site, output):
    site = site.resolve()
    result = verify_site(site)
    sidecar = output.with_name(output.name + ".sha256")
    if output.exists() or sidecar.exists() or output.resolve().is_relative_to(site):
        raise ValueError("Choose a fresh ZIP destination outside the HTML directory")
    files = {}
    for item in sorted(site.rglob("*")):
        if item.is_symlink():
            raise ValueError("Unexpected symlink in guide")
        if item.is_file():
            files[item.relative_to(site).as_posix()] = item
    if "index.html" not in files or "components/system-terminal.html" not in files:
        raise ValueError("Incomplete guide")
    with ZipFile(output, "x", ZIP_DEFLATED, compresslevel=9) as bundle:
        for name, item in files.items():
            bundle.writestr(name, item.read_bytes())
    with ZipFile(output) as bundle:
        if bundle.testzip() is not None or bundle.namelist() != list(files):
            raise ValueError("Unexpected archive contents")
        for name, item in files.items():
            if bundle.read(name) != item.read_bytes():
                raise ValueError("The archive differs from the verified guide")
    digest = hashlib.sha256(output.read_bytes()).hexdigest()
    sidecar.write_text(f"{digest}  {output.name}\n", encoding="utf-8")
    return dict(**result, status="PASS", files=len(files), sha256=digest)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("site", type=Path)
    cli.add_argument("output", type=Path)
    args = cli.parse_args()
    print(json.dumps(package(args.site, args.output)))
