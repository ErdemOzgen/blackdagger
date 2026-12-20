"""Check local handbook links and the sibling repositories without network access."""

import hashlib
import json
from pathlib import Path
import re
from urllib.parse import unquote, urlsplit

from check_docs import COMPONENTS, DOCS, MANAGEMENT

ROOT = DOCS.parents[1]


def verify_links(file):
    content = file.read_text(encoding="utf-8")
    links = re.findall(r'\]\(([^)]+)\)|<img [^>]*src="([^"]+)"', content)
    checked = 0
    for md, img in links:
        url = urlsplit(md or img)
        if url.scheme == "https" and not img:
            continue
        target = (file.parent / unquote(url.path)).resolve() if url.path else file
        if url.scheme or url.netloc or not target.is_relative_to(ROOT) or not target.is_file():
            raise ValueError(f"Broken local link in {file.name}: {md or img}")
        if url.fragment:
            source = target.read_text(encoding="utf-8")
            headings = (re.findall(r"^#+ (.+)$", source, re.M) if target.suffix == ".md"
                        else re.findall(r"^([^\n]+)\n[-=~^]{3,}$", source, re.M))
            slugs = {re.sub(r"[^a-z0-9]+", "-", h.lower()).strip("-") for h in headings}
            if unquote(url.fragment) not in slugs:
                raise ValueError(f"Missing heading for {md}")
        checked += 1
    if not checked:
        raise ValueError(f"No links checked for {file.name}")
    return checked


def verify_workspace():
    files = [DOCS / "README.md", DOCS.parent / "MANAGEMENT.md", ROOT / "blackcart/MANAGEMENT.md"]
    for repo in ["blackdagger", "blackcart", "blackdagger-web-kit", "blackdagger-github-infra"]:
        files.append(ROOT / repo / "README.md")
    inventory = 0
    for category, expected in (("default", 14), ("cart", 40), ("devsecops", 10)):
        repo = ROOT / "flow" / ("blackdagger-" + category)
        files.extend((repo / "README.md", repo / "ARCHIVE.md"))
        archive = (repo / "ARCHIVE.md").read_text(encoding="utf-8")
        if list(repo.glob("*.yaml")):
            raise ValueError(f"Unexpected top-level legacy YAML in {category}")
        legacy = sorted((repo / "legacy-archive").glob("*.yaml"))
        if len(legacy) != expected or archive.count("| Excluded ·") != expected:
            raise ValueError(f"Review historical inventory in {category}")
        for path in legacy:
            if path.is_symlink() or f"`{path.name}` | `{hashlib.sha256(path.read_bytes()).hexdigest()}`" not in archive:
                raise ValueError(f"Historical inventory drift in {category}")
            inventory += 1

    table = (COMPONENTS / "workflow-collections.rst").read_text(encoding="utf-8")
    examples = json.loads((MANAGEMENT / "library.json").read_text(encoding="utf-8"))
    if len(examples) != 30:
        raise ValueError("Check the collection sizes")
    calculations = {"length": len, "min": min, "max": max, "add": sum,
                    "unique | length": lambda xs: len(set(xs))}
    for example in examples:
        if example.get("mode") == "actions":
            if f"``{example['id']}``\n     - Portable actions (" not in table:
                raise ValueError(f"Check the documented actions summary for {example['id']}")
            continue
        steps = re.findall(r"- name: ([\w-]+)\n(?:    depends: [^\n]+\n)?    executor: jq\n"
                           r"    command: '\.items \| ([^']+)'\n    script: \|\n      (\{[^\n]+\})",
                           example["yaml"])
        if not steps or len(steps) != example["yaml"].count("- name:"):
            raise ValueError("Review updated sample format")
        output = ", ".join(f"{name} {calculations[op](json.loads(obj)['items'])}"
                           for name, op, obj in steps)
        if f"``{example['id']}``\n     - {output}\n" not in table:
            raise ValueError(f"Check the documented outputs for {example['id']}")
    return dict(status="PASS", markdownFiles=len(files), localLinks=sum(map(verify_links, files)),
                legacyInventory=inventory, sampleOutputs=len(examples))


if __name__ == "__main__":
    print(json.dumps(verify_workspace()))
