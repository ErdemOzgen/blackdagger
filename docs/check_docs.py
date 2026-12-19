"""Check the offline site and compare documented examples with this checkout."""

import argparse
from html.parser import HTMLParser
import json
from pathlib import Path
import re
import textwrap
from urllib.parse import unquote, urlsplit

DOCS = Path(__file__).resolve().parent
SOURCE = DOCS / "source"
COMPONENTS = SOURCE / "components"
MANAGEMENT = DOCS.parent / "internal/management"


class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links = []
        self.ids = set()

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if "id" in attrs:
            self.ids.add(attrs["id"])
        for key in ("href", "src"):
            if key not in attrs:
                continue
            url = urlsplit(attrs[key])
            if not url.scheme and not url.netloc:
                self.links.append(url)
            elif tag != "a" or url.scheme not in ("https", "http", "mailto"):
                raise ValueError(f"External asset or unsupported link in <{tag}>")


def verify_site(site):
    site = site.resolve()
    pages = {}
    for page in site.rglob("*.html"):
        scan = Links()
        scan.feed(page.read_text(encoding="utf-8"))
        scan.close()
        pages[page] = scan
    for source in SOURCE.rglob("*.rst"):
        if "_static" in source.parts:
            continue
        name = source.relative_to(SOURCE).with_suffix(".html")
        if site / name not in pages:
            raise ValueError(f"Page missing from site: {name}")
    checks = 0
    for page, scan in pages.items():
        for link in scan.links:
            target = (page.parent / unquote(link.path)).resolve() if link.path else page
            if not target.is_relative_to(site) or not target.is_file():
                raise ValueError(f"Broken link in {page.name}: {link.path}")
            if link.fragment and target in pages and unquote(link.fragment) not in pages[target].ids:
                raise ValueError(f"Broken anchor in {page.name}: {link.fragment}")
            checks += 1
    return dict(pages=len(pages), internalLinks=checks)


def blocks(topic, language):
    text = (COMPONENTS / f"{topic}.rst").read_text(encoding="utf-8")
    pattern = rf"^\.\. code-block:: {language}\n\n((?:   .*\n|\n)+)"
    return [textwrap.dedent(s).strip() for s in re.findall(pattern, text + "\n", re.M)]


def check_index():
    links = re.findall(r"\]\(([^)]+)\)", (DOCS / "README.md").read_text(encoding="utf-8"))
    if not links:
        raise ValueError("Missing documentation index")
    for link in links:
        if not (DOCS / link).is_file():
            raise ValueError(f"Broken documentation index link: {link}")
    return len(links)


def check_catalogs():
    def read(name):
        return (MANAGEMENT / name).read_text(encoding="utf-8")

    def covered(topic, entries, minimum, literal=True):
        page = (COMPONENTS / f"{topic}.rst").read_text(encoding="utf-8")
        if len(set(entries)) < minimum:
            raise ValueError(f"Check the catalog reader for {topic}")
        for name in entries:
            if (f"``{name}``" if literal else name) not in page:
                raise ValueError(f"{topic} is missing {name}")
        return len(entries)

    library = [row["title"] for row in json.loads(read("library.json"))]
    fields = read("actions.go").split("var actionFields = ", 1)[1].split("\n}", 1)[0]
    actions = re.findall(r'"([\w.]+)":\s*{', fields)
    stdio = read("mcp.go").split("var pilot = ", 1)[1].split("}", 1)[0]
    http = read("mcp_http.go").split("var additionalTools = ", 1)[1].split("\n}", 1)[0]
    tools = re.findall(r'"(\w+)"', stdio) + re.findall(r'^\s*\{"(\w+)",', http, re.M)
    help_text = read("web/terminal.js").split("const help = [", 1)[1].split("\n]", 1)[0]
    commands = ["help", *re.findall(r"\['([^']+)',", help_text)]
    count = 0
    for page in COMPONENTS.glob("*.rst"):
        examples = blocks(page.stem, "json")
        if len(examples) != page.read_text(encoding="utf-8").count(".. code-block:: json"):
            raise ValueError(f"Cannot read all JSON blocks in {page.name}")
        for example in examples:
            json.loads(example)
            count += 1
    if count < 7:
        raise ValueError("Missing portable JSON examples")
    config = read("../config/config.go")
    env = re.findall(r'viper\.BindEnv\("[^"]+", "([A-Z_]+)"\)', config)
    classic = (SOURCE / "config.rst").read_text(encoding="utf-8")
    if not env or any(f"``{name}``" not in classic for name in env):
        raise ValueError("Check classic environment variables against config.go")
    return dict(
        indexLinks=check_index(),
        explicitEnvBindings=len(env),
        templates=covered("blackdagger-yamls", library, 15, literal=False),
        actions=covered("blackdagger-yamls", actions, 16),
        mcpTools=covered("mcp", tools, 17),
        terminalCommands=covered("commands", commands, 17),
        jsonExamples=count,
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("site", type=Path)
    args = parser.parse_args()
    print(json.dumps({**verify_site(args.site), **check_catalogs(), "status": "PASS"}))
