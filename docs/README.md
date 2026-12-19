# BlackDagger documentation

Start with [platforms and editions](source/platforms.rst), [installation](source/installation.rst) and [the first workflow](source/quickstart.rst). The [system overview](source/framework-intro.rst) follows a result across the dashboard, companion, CLI and MCP using its project, workflow and run IDs.

Use [the tested build and feature matrix](source/components/build-matrix.rst) to match the application to its evidence. [Workflow collections](source/components/workflow-collections.rst) lists all 15 verified offline examples and the static compatibility audit of all 64 historical YAML files.

## Choose a platform

| Environment | What to use | Coverage for 2.6.1-local |
| --- | --- | --- |
| Windows 11 x64 | Standalone management EXE with an embedded UI | Unsigned cross-build. Native checks W02, W05 and W06 remain open. The owner performs the 11 manual checks. |
| macOS | Management or classic CLI, server and scheduler | ARM64 host and browser coverage. Intel runtime unverified. |
| Linux | Management, classic CLI, server and scheduler | Management ran in ARM64 Docker. Native desktop and other CPU targets need separate tests. |
| Docker | [Linux image](source/docker.rst) and [local Compose](source/docker-compose.rst) for BlackDagger or Blackcart | ARM64 container coverage. Select the architecture of the Docker engine. |
| Browser | Local application URL, optional Chromium Web Kit extension | Desktop Chromium and narrow layouts. Mobile OS, Safari and Firefox remain unverified. |

Use different ports and directories when running both editions. The portable Windows program accepts management commands. Classic scheduling and the portable workflow engine use separate data stores.

## Portable management

| Task | Guide |
| --- | --- |
| Read counts, paginate 101+ runs, inspect attempts, compare revisions, use folder Wiki | [Dashboard, runs and runbooks](source/components/management.rst) |
| Write a definition, use the three workflow collections, review imports | [15 templates, structured steps, 16 actions and custom wrappers](source/components/blackdagger-yamls.rst) |
| Run a local command or diagnose an attempt | [Management CLI, workflow Terminal and Diagnostics](source/components/commands.rst) |
| Watch embedded GoTTY telemetry and manage admin sessions/audit | [System Terminal, dedicated admin role and security boundaries](source/components/system-terminal.rst) |
| Understand access, admin routes, freshness and pagination | [Portable API v2](source/components/api.rst) |
| Migrate classic snapshots or restore a workspace | [Files, import and backups](source/components/storage.rst) |
| Connect Codex, Claude Code or Generic MCP clients | [Stdio, scoped HTTP (up to 17 tools) and MCP approval](source/components/mcp.rst) |
| Pair, record, approve and replay a local demo | [Web Kit](source/components/web-kit.rst) |
| Verify local packages or inspect historical metadata | [Blackcart](source/components/blackcart.rst) and [GitHub Infra](source/components/github-infra.rst) |
| Compare findings and review the Assistant's work | [Evidence, quality decisions and budgets](source/components/review.rst) |
| Diagnose problems or check a candidate | [Troubleshooting](source/faq.rst) and [verification, Windows and rollback](source/components/verification.rst) |

**Terminal** accepts 17 workflow commands. **Diagnostics** offers six controls for the selected attempt. **System Terminal** displays read-only GoTTY measurements plus dedicated administrator session and audit controls (with interactive host OS shell disabled by security policy). The default MCP profile reads summaries; opt-in scopes (`evidence,inventory,docs`) and `-mcp-review` extend read and human-reviewed proposal tools while keeping all admin routes strictly off-limits.

## Classic BlackDagger

- Start with the [CLI](source/cli.rst), [web interface](source/web_interface.rst) and [REST API v1](source/rest.rst).
- Write [DAG YAML](source/yaml_format.rst) using [examples](source/examples.rst), [sub-workflows](source/advanced.rst), [imports](source/roadmap_features/03_imports.rst) and [callbacks](source/roadmap_features/04_lifecycle_callbacks.rst).
- Review [executors](source/executors.rst), [scheduling](source/scheduler.rst) and [notifications](source/email.rst) before enabling jobs.
- Configure [paths and log forwarding](source/config.rst), [nodes](source/remote.rst), [browser authentication](source/auth.rst) and [API tokens](source/api_token.rst).
- See [development](source/contrib.rst) and the [historical roadmap](source/roadmap_updates.rst) for implementation context.

## Build and check the English guide

Run these commands from this directory in a separate Python 3.12 environment. Install the pinned requirements from a reviewed package cache. The normal build needs no product binary or screenshots.

```sh
python -m pip install -r requirements.txt
make check
```

Open `build/html/index.html`. The check treats Sphinx warnings as errors, validates internal pages, links and anchors, parses the portable JSON examples and checks the catalogs against this checkout. External reference links are not fetched. Without Make, run the following commands.

```sh
python -m sphinx -E -W -b html -d build/doctrees source build/html
python -B check_docs.py build/html
```

To exercise the examples on Linux or macOS, build the matching host binary first. These tests use temporary directories and a short-lived listener on numeric loopback. They check workflow validation, the four quality decisions, snapshot migration, API responses, example metadata, report comparison and the quickstart calculation.

```sh
make -C .. management
make check-examples
```

## Check the shared checkout

Use `make check-workspace` here when BlackDagger, Blackcart, Web Kit, GitHub Infra and the three `flow/` repositories share the same parent workspace. This verifies 13 Markdown files, validates the library indexes (15 offline examples), verifies the documented outputs and compares all 64 legacy file digests and static compatibility records with their inventories. It reads legacy files only for hashing.

## Local illustrated edition

The private builder needs the reviewed `artifacts/readme/images.json` gallery, the corresponding PNGs and their original evidence in the shared workspace. It checks each digest against both files and the generated copy. Use a fresh output directory for each run. Omitting `--output` selects the handoff location `artifacts/guide`. Keep existing evidence intact.

```sh
python -B build_private.py --output build/illustrated
node check_browser.cjs build/illustrated
```

The current 43-image index includes all four System Terminal views automatically. To supplement an older 39-image gallery, pass `--gotty ../../artifacts/gotty` to `build_private.py`. Review the original host and Linux captures first. In that private evidence directory, `guide-review.json` must contain `reviewed` set to true and an `images` map from each reviewed relative PNG path to its SHA-256 digest. The builder checks the selected images against their browser results and the generated copies.

To package a tested local copy, use `python -B package_guide.py build/illustrated build/guide.zip`. It checks every ZIP member against the site and writes a SHA-256 sidecar. Unpack into a fresh private directory and open `index.html`. The archive is self-contained and keeps the images offline.

Open `build/illustrated/index.html`. Select a figure to view it at full resolution. The browser check needs Playwright and its matching Chromium build. It checks local navigation, search, images, English labels, dark styling and table layouts at 1440 and 390 CSS pixels. Run `node check_browser.cjs build/html` for the text edition. Keep generated HTML, ZIP files, screenshots and reports out of version control.

## Refresh the private image index

The GoTTY handoff uses the local lane `QA-37937194`, the matching `artifacts/gotty/` results, and Classic checks in `artifacts/docs-current/`. The latter directory contains a separate `review.json` binding the reviewed supplement and Classic images, operations record, Classic results and OCR record to their digests. Review screenshots against the actual assertions and privacy requirements before recording approval. An OCR scan alone cannot grant approval.

From the common workspace, verify the existing evidence and produce a separate gallery in a fresh sibling directory.

```sh
python3 -B blackdagger/acceptance/gallery.py QA-37937194 --gotty --output artifacts/readme-review
node blackdagger/docs/check_gallery.cjs
node blackdagger/acceptance/map.cjs
```

Compare `readme-review/images.json` to the installed `artifacts/readme/images.json`. The gallery check compares the 43 illustrations with the original files and verifies every local link at two widths. The map check exercises the installed gallery and guide, including the four terminal screens. Preserve the previous outputs and checksums before replacing any installed copy. Older galleries can be reproduced without `--gotty` using their original matching binary and evidence set.
