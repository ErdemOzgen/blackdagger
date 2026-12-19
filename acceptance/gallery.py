"""Verify previously reviewed originals and assemble an offline image index."""

import argparse, hashlib, html, json, re, shutil, subprocess, sys
from pathlib import Path

art = Path("artifacts")


def read(p):
    return json.loads(p.read_text())


def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


def require(value):
    if not value:
        raise ValueError("GALLERY_INPUT")


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("run")
parser.add_argument("--gotty", action="store_true", help="Use the local GoTTY evidence set")
parser.add_argument("--output", type=Path, default=art / "readme")
args = parser.parse_args()
run = args.run
require(re.fullmatch(r"QA-\d+", run))
lane_root = art / ("docker-" + run[3:]) if args.gotty else art
root = lane_root / "evidence" / run
candidate = art / "gotty" if args.gotty else art
docs = art / "docs-current" if args.gotty else art
builds = read(root / "builds.json")
lane = read(lane_root / "lane.json" if args.gotty else root / "docker-lane.json")
release = read(candidate / "release-manifest.json")
classic = read(docs / "classic.json")
require(lane["exit"] == lane["cleanup"] == 0 and lane["run"] == run)
require(builds["host"] == lane["binary"] == release["linuxSha256"])
require(builds["extension"] == lane["extension"] == release["companionSha256"])
require(
    classic["sha256"] == sha(Path("blackdagger/bin/blackdagger"))
    and classic["status"] == "PASS"
)
operations = read(candidate / "operations/result.json")
approval = read(docs / "review.json" if args.gotty else art / "operations/review.json")
if args.gotty:
    require(approval["classicSha256"] == sha(docs / "classic.json"))
    require(approval["ocrSha256"] == sha(candidate / "ocr.json"))
    require(len(set(classic["cases"])) == 17)
    require(operations["platform"] == "darwin-arm64" and builds["platform"] == "linux-arm64")
    reviewed = {r["image"]: r["sha256"] for r in read(candidate / "ocr.json")}
require(
    approval["reviewed"] is True
    and approval["resultSha256"] == sha(candidate / "operations/result.json")
    and operations["candidate"] == (release["hostSha256"] if args.gotty else builds["host"])
    and operations["status"] == "PASS"
    and len(set(operations["checks"])) == 26
    and len(operations["captures"]) == 12
)
for key, digest in operations["captures"].items():
    require(re.fullmatch(r"[a-z-]+", key))
    image = candidate / "operations" / (key + ".png")
    require(not image.is_symlink() and sha(image) == digest)
    if args.gotty:
        require(reviewed[str(image)] == digest)
browser = sha(root / "builds.json")
checks = read(root / "assertions.json")
extra = read(root / "supplement/result.json")
require(
    extra["candidateSha256"] == browser
    and extra["status"] == "PASS"
    and len(extra["assertions"]) == extra["passed"]
    and all(i["ok"] for i in extra["assertions"])
)
review = approval if args.gotty else read(art / "supplement-review.json")
require(review["reviewed"] is True)
for key, digest in review["images"].items():
    p = art / key
    require(
        p.parent in [root / "supplement", docs / "classic"]
        and not p.is_symlink()
        and sha(p) == digest
    )
stages = []
for i in range(5):
    stage = root / ("S" + str(i))
    subprocess.run(
        [sys.executable, "-B", "plan/tools/evidence.py", "check", stage], check=True
    )
    data = read(stage / "run.json")
    require(data["candidateSha256"] == browser)
    for k, v in data["cases"].items():
        require(
            v["status"] == checks[k]["status"] == "PASS"
            and v["passed"] == len(checks[k]["assertions"])
            and all(a["ok"] for a in checks[k]["assertions"])
        )
    stages.append(
        (stage, len(data["cases"]), sum(c["passed"] for c in data["cases"].values()))
    )
out = args.output
require(not out.is_symlink() and out.resolve().parent == art.resolve())
require(out.name == "readme" or (out.name.startswith("readme-") and not out.exists()))
out.mkdir(exist_ok=True)
logo = Path("blackdagger/assets/images/blackdaggerReadme.png")
shutil.copyfile(logo, out / "blackdagger.png")
rows = []


def capture(group, key, title, file):
    base = docs if file.startswith("classic/") else candidate if file.startswith("operations/") else root
    src = base / file
    if src.parent in [root / "supplement", docs / "classic"]:
        require(review["images"][str(src.relative_to(art))] == sha(src))
    if args.gotty and src.parent == root / "supplement":
        require(reviewed[str(src)] == sha(src))
    name = key + ".png"
    target = out / name
    require(not target.is_symlink() and not src.is_symlink())
    if not target.exists():
        shutil.copyfile(src, target)
    require(sha(target) == sha(src))
    identity = classic["sha256"] if group == "Classic" else operations["candidate"] if group == "Operations" else browser
    platform = "darwin-arm64" if group == "Classic" or (group == "Operations" and args.gotty) else "linux-arm64"
    proof = (docs / "classic.json" if group == "Classic" else candidate / "operations/result.json"
             if group == "Operations" else root / "supplement/result.json" if src.parent == root / "supplement"
             else src.parent.parent / "run.json")
    rows.append(
        dict(
            group=group,
            name=name,
            title=title,
            source=str(src.relative_to(art)),
            sha256=sha(src),
            candidateSha256=identity,
            platform=platform,
            binarySha256=builds["host"] if identity == browser else identity,
            result=str(proof.relative_to(art)),
            **({"extensionSha256": builds["extension"]} if identity == browser else {}),
        )
    )


for key, title in [
    ("overview", "Workflow states across nine local examples"),
    ("library", "The nine reviewed templates"),
    ("editor", "YAML and the dependency graph"),
    ("output", "Response times from six samples"),
    ("history", "Previous attempts in run history"),
    ("retry", "Retrying the latest failed run"),
    ("attempt", "The second attempt links to its parent"),
]:
    capture("Management", key, title, "supplement/" + key + ".png")
for group, key, title, src in [
    ("Management", "filters", "One failure among 101 workflows", "S1/FLOW-03/outcome"),
    (
        "Management",
        "cycle",
        "Validation blocks a dependency cycle",
        "S1/FLOW-05/outcome",
    ),
    (
        "Management",
        "diagnostics",
        "Local diagnostics for a selected run",
        "S2/FLOW-09/outcome",
    ),
    (
        "Management",
        "inventory",
        "An optional Blackcart package is missing",
        "S2/FLOW-10/outcome",
    ),
    (
        "Connections",
        "pairing",
        "Codex and Web Kit in one workspace",
        "supplement/companion",
    ),
    ("Connections", "claude", "Claude Code setup and read tools", "supplement/claude"),
    (
        "Connections",
        "connections-compact",
        "Connections on a narrow screen",
        "supplement/connections-compact",
    ),
    ("Connections", "connected", "One active Web Kit grant", "supplement/connected"),
    ("Connections", "restored", "The same run after a restart", "supplement/restored"),
    ("Web Kit", "status", "A paired read-only popup", "S3/FLOW-12/action"),
    ("Web Kit", "recording", "Recording the selected demo tab", "S3/FLOW-13/action"),
    ("Web Kit", "review", "Reviewing three permitted actions", "S3/FLOW-13/outcome"),
    (
        "Web Kit",
        "replay",
        "One approved replay with step results",
        "S3/FLOW-14/outcome",
    ),
    ("Web Kit", "ambiguity", "Ambiguous controls stop playback", "S3/FLOW-15/outcome"),
    (
        "Evidence",
        "comparison",
        "A partial comparison and export preview",
        "S3/FLOW-17/action",
    ),
    ("Evidence", "sources", "Local metadata and delivery health", "S3/FLOW-18/outcome"),
    (
        "Evidence",
        "assistant",
        "Three local roles and a review draft",
        "S4/FLOW-19/outcome",
    ),
    (
        "Evidence",
        "budget",
        "Work pauses at the shared budget limit",
        "S4/FLOW-20/outcome",
    ),
    (
        "Evidence",
        "finding",
        "Reviewing a new finding at its source",
        "S4/FLOW-21/outcome",
    ),
    (
        "Classic",
        "classic-dashboard",
        "101 workflows across multiple pages",
        "classic/dashboard",
    ),
    ("Classic", "classic-list", "The classic DAG list", "classic/list"),
]:
    capture(group, key, title, src + ".png")
for key, title in [
    ("editor", "Select a step to locate its YAML"),
    ("terminal-start", "Check steps before starting a workflow"),
    ("terminal-result", "Inspect a waiting run from the terminal"),
    ("run-waiting", "A maintainer decides whether to continue"),
    ("run-source", "Compare the graph with the recorded YAML"),
    ("step-log", "Read masked output for one step"),
    ("run-error", "Locate a missing artifact and retry"),
    ("wiki-preview", "Preview a workflow runbook"),
    ("wiki-saved", "Follow a saved runbook and its dependency graph"),
    ("mcp-preview", "Review the proposed workflow in Connections"),
    ("mcp-applied", "The applied proposal leaves the review queue"),
]:
    require(key in operations["captures"])
    capture("Operations", "op-" + key, title, "operations/" + key + ".png")
if args.gotty:
    terminal = read(candidate / "guide-review.json")
    require(terminal["reviewed"] is True)
    for relative, title in [
        ("Management-live.png", "Watch project counts and process measurements"),
        ("Classic-live.png", "Inspect the Classic process on the local node"),
        ("Management-mobile.png", "Follow the stream at a 390-pixel viewport width"),
        ("linux/Management-live.png", "Check the management process in Docker"),
    ]:
        src = candidate / relative
        result = src.with_name("result.json")
        record = read(result)
        linux = relative.startswith("linux/")
        identity = (builds["host"] if linux else
                    classic["sha256"] if src.stem.startswith("Classic") else release["hostSha256"])
        require(record["platform"] == ("linux-arm64" if linux else "darwin-arm64"))
        require(record["status"] == "PASS" and len(record["checks"]) == (12 if linux else 21))
        require(record["binaries"][src.stem.split("-")[0]] == identity)
        require(not src.is_symlink() and record["captures"][src.stem] == sha(src)
                == terminal["images"][relative] == reviewed[str(src)])
        name = "gotty-" + relative.lower().replace("/", "-")
        target = out / name
        require(not target.is_symlink())
        if not target.exists():
            shutil.copyfile(src, target)
        require(sha(target) == sha(src))
        rows.append(dict(group="System Terminal", name=name, title=title,
                         source=str(src.relative_to(art)), sha256=sha(src),
                         candidateSha256=identity, platform=record["platform"],
                         binarySha256=identity, result=str(result.relative_to(art))))
require(len(rows) == len(set(r["name"] for r in rows)) == (43 if args.gotty else 39))
(out / "images.json").write_text(json.dumps(rows, indent=2) + "\n")
groups = list(dict.fromkeys(r["group"] for r in rows))
page = """<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>BlackDagger | Product gallery</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#171617;color:#fffefe;color-scheme:dark;font:16px/1.5 system-ui,sans-serif}
header{background:#212121;color:white;padding:30px 6% 28px}main{width:88%;max-width:1460px;margin:auto;padding-bottom:60px}
header:before{content:'';float:left;width:96px;height:110px;margin:0 24px 12px 0;background:center/contain no-repeat url(blackdagger.png)}h1{font-size:clamp(24px,3vw,38px);letter-spacing:-.025em;margin:8px 0}h2{margin:42px 0 15px;letter-spacing:-.035em;font-size:26px}
small{color:#ccc;text-transform:uppercase;letter-spacing:.11em;font-weight:650}p{margin:6px 0}header p{color:#ddd}
nav{clear:both;display:flex;flex-wrap:wrap;gap:14px;margin-top:24px}a{color:#eee;text-underline-offset:4px}nav a{color:white;font-weight:600}
section{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(465px,100%),1fr));gap:22px}
figure{margin:0;border:1px solid #424242;border-radius:4px;background:#1e1e1e;overflow:hidden}
img{display:block;width:100%;aspect-ratio:14/9;object-fit:contain;background:#121212}
figure a{display:block}figure:hover{border-color:#aaa}
figcaption{padding:16px 19px;font-weight:650}code{display:block;font:12px/1.6 monospace;color:#ccc;overflow-wrap:anywhere}
</style><header><small>BlackDagger · Local review</small><h1>Product gallery</h1>
<p>Open any capture at full resolution. All views use synthetic data in Chromium.</p>
<p>Each caption identifies the platform and links to the test record. Select a screen to enlarge it.</p><nav>"""
for group in groups + ["Tests"]:
    page += '<a href="#' + group.lower().replace(" ", "-") + '">' + group + "</a>"
page += "</nav></header><main>"
for group in groups:
    page += (
        '<h2 id="' + group.lower().replace(" ", "-") + '">' + group + "</h2><section>"
    )
    for r in rows:
        if r["group"] != group:
            continue
        name, title = r["name"], html.escape(r["title"])
        page += f'<figure><a href="{name}"><img src="{name}" alt="{title}"></a><figcaption>{title}<code>{r["platform"]} · {r["binarySha256"][:12]}</code><a href="../{r["result"]}">Test record</a></figcaption></figure>'
    page += "</section>"
page += '<h2 id="tests">Workflow results</h2><p>Each stage links to the captured results and the original action and outcome pairs.</p>'
ops = (candidate / "operations/results.png").relative_to(art)
page += f'<p><a href="../{ops}">Operations · 26 checks</a></p>'
if args.gotty:
    page += '<p>System Terminal · <a href="../gotty/results.png">macOS · 21 checks</a> · <a href="../gotty/linux/results.png">Docker · 12 checks</a></p>'
for stage, n, passed in stages:
    base = "../" + str(stage.relative_to(art)) + "/"
    page += f'<p><a href="{base}results.png">{stage.name} · {n} workflows · {passed} checks</a></p>'
    for k in read(stage / "run.json")["cases"]:
        page += f'<p>{k} &nbsp; <a href="{base}{k}/action.png">Action</a> &nbsp; <a href="{base}{k}/outcome.png">Outcome</a></p>'
page += '<p><a href="images.json">Image provenance and SHA-256</a></p></main></html>'
(out / "index.html").write_text(page)
(out / "README.md").write_text(
    "# Reviewed product captures\n\nOpen [the gallery](index.html) and [the source map](images.json). Keep these local until publication is authorized.\n\n"
    + "\n".join("## {}\n\n".format(group) + "\n".join(
        "![{title}]({name})\n\n{title} · {platform} · [Test record](../{result})\n".format(**r)
        for r in rows if r["group"] == group) for group in groups)
)
print("GALLERY_OK", len(rows))
