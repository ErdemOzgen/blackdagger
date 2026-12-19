"""Build the full offline guide with the locally reviewed illustrations."""

import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

from check_docs import DOCS, SOURCE, verify_site

ARTIFACTS = DOCS.parents[1] / "artifacts"
GALLERY = ARTIFACTS / "readme"
SECTIONS = {
    "components/management": [
        "overview", "filters", "history", "retry", "attempt", "diagnostics",
        "op-run-waiting", "op-run-source", "op-step-log", "op-run-error",
        "op-wiki-preview", "op-wiki-saved",
    ],
    "components/blackdagger-yamls": ["library", "editor", "op-editor", "output", "cycle"],
    "components/commands": ["op-terminal-start", "op-terminal-result"],
    "components/storage": ["restored"],
    "components/blackcart": ["inventory"],
    "components/mcp": [
        "pairing", "claude", "connections-compact", "op-mcp-preview", "op-mcp-applied",
    ],
    "components/web-kit": ["connected", "status", "recording", "review", "replay", "ambiguity"],
    "components/github-infra": ["sources"],
    "components/review": ["comparison", "assistant", "budget", "finding"],
    "web_interface": ["classic-dashboard", "classic-list"],
}


def add_figures(stage):
    index = json.loads((GALLERY / "images.json").read_text(encoding="utf-8"))
    rows = {r["name"]: r for r in index}
    names = [key + ".png" for keys in SECTIONS.values() for key in keys]
    terminal = {name: row for name, row in rows.items() if name.startswith("gotty-")}
    if len(index) != len(rows) or sorted(names) != sorted(set(rows) - set(terminal)):
        raise ValueError("Gallery changed. Review the image list before building.")
    images = stage / "images"
    images.mkdir()
    for topic, keys in SECTIONS.items():
        page = stage / (topic + ".rst")
        platform = "macOS ARM64" if topic == "web_interface" else "Linux ARM64 in Docker"
        with page.open("a", encoding="utf-8") as f:
            f.write("\nReviewed views\n--------------\n\n")
            f.write("Chromium with synthetic data. Select an image for full size.\n")
            for key in keys:
                name = key + ".png"
                row = rows[name]
                image = GALLERY / name
                original = ARTIFACTS / row["source"]
                for path, root in ((image, GALLERY), (original, ARTIFACTS)):
                    if path.is_symlink() or not path.resolve().is_relative_to(root.resolve()):
                        raise ValueError(f"Unexpected image path for {name}")
                    if hashlib.sha256(path.read_bytes()).hexdigest() != row["sha256"]:
                        raise ValueError(f"Image changed: {name}")
                title = row["title"]
                if "platform" in row:
                    platform = {"darwin-arm64": "macOS ARM64", "linux-arm64": "Linux ARM64 in Docker"}[row["platform"]]
                if not re.fullmatch(r"[a-zA-Z0-9 ,.-]+", title):
                    raise ValueError(f"Review the caption for {name}")
                shutil.copyfile(image, images / name)
                prefix = "../" if page.parent != stage else ""
                f.write(f"\n.. figure:: /images/{name}\n   :alt: {title}\n"
                        f"   :target: {prefix}_images/{name}\n\n   {title} ({platform})\n")
    return rows, terminal


def add_terminal_figures(stage, directory):
    base = directory.resolve()
    if not base.is_relative_to(ARTIFACTS.resolve()):
        raise ValueError("Keep private evidence in artifacts")
    review = json.loads((base / "guide-review.json").read_text())
    if review.get("reviewed") is not True:
        raise ValueError("Review terminal screenshots first")
    rows = {}
    captions = {
        "Management-live.png": "Portable management on macOS with a completed workflow",
        "Classic-live.png": "Classic on macOS with the local node selected",
        "Management-mobile.png": "Portable management at a 390-pixel viewport width",
        "linux/Management-live.png": "Management on Linux ARM64 in Docker",
    }
    with (stage / "components/system-terminal.rst").open("a", encoding="utf-8") as page:
        page.write("\nReviewed views\n--------------\n")
        for relative, caption in captions.items():
            source = base / relative
            if source.is_symlink() or not source.resolve().is_relative_to(base):
                raise ValueError("Unexpected screenshot path")
            result = json.loads(source.with_name("result.json").read_text())
            digest = hashlib.sha256(source.read_bytes()).hexdigest()
            if (result["status"] != "PASS" or not result["checks"]
                    or result["captures"][source.stem] != digest
                    or review["images"][relative] != digest):
                raise ValueError("Unverified terminal screenshot")
            name = "gotty-" + relative.lower().replace("/", "-")
            shutil.copyfile(source, stage / "images" / name)
            rows[name] = {"sha256": digest}
            page.write(f"\n.. figure:: /images/{name}\n   :alt: {caption}\n"
                       f"   :target: ../_images/{name}\n\n   {caption}\n")
    return rows


def build(output, gotty=None):
    report = output.with_name(output.name + "-check.json")
    if output.exists() or report.exists():
        raise FileExistsError("Use a fresh destination for the private guide")
    with tempfile.TemporaryDirectory() as d:
        stage = Path(d) / "source"
        site = Path(d) / "html"
        shutil.copytree(SOURCE, stage, ignore=shutil.ignore_patterns("_static", "__pycache__"))
        for path in ("_static/css/custom.css", "_static/js/guide.js", "_static/logo.png"):
            (stage / path).parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(SOURCE / path, stage / path)
        rows, terminal = add_figures(stage)
        if terminal or gotty:
            selected = add_terminal_figures(stage, gotty or ARTIFACTS / "gotty")
            if terminal:
                if set(terminal) != set(selected):
                    raise ValueError("Check the System Terminal gallery")
                for name, entry in terminal.items():
                    copy = GALLERY / name
                    original = ARTIFACTS / entry["source"]
                    if (copy.is_symlink() or original.is_symlink()
                            or not original.resolve().is_relative_to(ARTIFACTS.resolve())
                            or entry["sha256"] != selected[name]["sha256"]
                            or hashlib.sha256(original.read_bytes()).hexdigest() != entry["sha256"]
                            or hashlib.sha256(copy.read_bytes()).hexdigest() != entry["sha256"]):
                        raise ValueError(f"Incorrect terminal image: {name}")
            rows.update(selected)
        subprocess.run(
            [sys.executable, "-m", "sphinx", "-q", "-E", "-W", "-b", "html",
             "-d", str(Path(d) / "cache"), stage, site],
            check=True,
        )
        result = verify_site(site)
        for name, row in rows.items():
            published = site / "_images" / name
            if hashlib.sha256(published.read_bytes()).hexdigest() != row["sha256"]:
                raise ValueError(f"Generated image differs: {name}")
        shutil.copytree(site, output)
        result.update(images=len(rows), status="PASS")
        report.write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")
        print(result)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=ARTIFACTS / "guide")
    parser.add_argument("--gotty", type=Path, help="Reviewed GoTTY evidence directory")
    args = parser.parse_args()
    build(args.output, args.gotty)
