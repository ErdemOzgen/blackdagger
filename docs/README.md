# BlackDagger Documentation

Start with [installation & zero-config launch](source/installation.rst), [your first workflow](source/quickstart.rst), and [platforms & editions](source/platforms.rst). The [system overview](source/framework-intro.rst) traces a single workflow run across the browser dashboard, Web Kit companion, unified CLI, and MCP using its project, workflow, and run IDs.

Use the [verified build and feature matrix](source/components/build-matrix.rst) to match your binary digest against tested evidence. [Workflow collections](source/components/workflow-collections.rst) catalogs all 30 shipped offline templates alongside the static compatibility audit of all 64 archived legacy YAML files under `legacy-archive/`.

## One binary across every platform

| Environment | Binary | Coverage for `3.0.0-local` |
| --- | --- | --- |
| macOS | Unified `bin/blackdagger` (+ optional `bin/blackdagger-classic`) | ARM64 host Go `-race`, CLI smoke/contracts/examples, and real Codex & Claude Code MCP verified. Intel runtime unverified. |
| Linux | Unified `blackdagger-linux` (+ optional legacy Classic) | Verified in isolated offline ARM64 Docker across 21 workflows, 33 integration checks, `start-all`, ecosystem, operations, System Terminal, and navigation. Native desktop and AMD64 need separate runs. |
| Docker | [Linux scratch image](source/docker.rst) and [local Compose](source/docker-compose.rst) (`blackdagger` or `blackcart`) | ARM64 container layouts, persistent volumes, and both Compose overlays verified. Match `GOARCH` to your Docker engine. |
| Windows 11 x64 | Unified standalone `blackdagger.exe` with `start-all` and embedded UI | Unsigned cross-build (`COMPILED_ONLY`). PE32+, SHA-256, SBOM, and 27 embedded assets parity verified. Native checks (`W02`, `W05`, `W06`) and 11 owner manual checks remain open. |
| Browser | Any local browser + optional Chromium Web Kit 2.4.2 companion | Desktop Chromium and 390px narrow viewport verified. Mobile OS, Safari, and Firefox remain unverified. |

## Unified BlackDagger (`3.0.0-local`)

| What you want to do | Guide |
| --- | --- |
| Launch everything with `blackdagger start-all` or customize `blackdagger.yaml` | [Unified CLI, configuration & workflow Terminal](source/components/commands.rst) |
| Inspect runs, paginate 101+ attempts, compare revisions, write folder Wiki runbooks | [Dashboard, runs & runbooks](source/components/management.rst) |
| Author offline workflows using 30 templates, 16 actions, and custom wrappers | [Workflow YAML, actions & templates](source/components/blackdagger-yamls.rst) |
| Watch live GoTTY metrics, manage admin sessions, and review security boundaries | [System Terminal & dedicated admin role](source/components/system-terminal.rst) |
| Connect OpenAI Codex, Claude Code, or Generic MCP clients (up to 17 tools) | [Codex, Claude Code & MCP](source/components/mcp.rst) |
| Understand API v2, single-use bootstrap unlock, config API, and pagination | [Portable API v2](source/components/api.rst) |
| Import Classic history snapshots or back up and restore workspaces | [Storage, migration & backups](source/components/storage.rst) |
| Pair Chromium Web Kit or run the approval-gated local demo | [Web Kit companion](source/components/web-kit.rst) |
| Verify local Blackcart packages or inspect retired GitHub Infra metadata | [Blackcart](source/components/blackcart.rst) and [GitHub Infra](source/components/github-infra.rst) |
| Compare JSON/SARIF evidence, run quality gates, and steer the local Assistant | [Evidence, quality & Assistant](source/components/review.rst) |
| Troubleshoot issues, verify Windows builds, or stage signed updates | [Troubleshooting](source/faq.rst) and [Verification & recovery](source/components/verification.rst) |

**Terminal** provides 17 workflow commands inside the browser. **Diagnostics** offers 6 fixed controls on any selected run. **System Terminal** displays live read-only GoTTY runtime metrics plus dedicated administrator session and audit controls—with interactive host OS shell execution disabled by security policy.

## Legacy Classic BlackDagger (Unix opt-in)

Build `make build-classic` (`bin/blackdagger-classic`) if you maintain existing Unix shell/cron DAG deployments:

- Start with the [Classic CLI](source/cli.rst), [web interface](source/web_interface.rst), and [REST API v1](source/rest.rst).
- Write [Classic DAG YAML](source/yaml_format.rst) using [examples](source/examples.rst), [sub-workflows](source/advanced.rst), [imports](source/roadmap_features/03_imports.rst), and [callbacks](source/roadmap_features/04_lifecycle_callbacks.rst).
- Review [executors](source/executors.rst), [scheduling](source/scheduler.rst), and [notifications](source/email.rst) before enabling automated jobs.
- Configure [paths & log forwarding](source/config.rst), [remote nodes](source/remote.rst), [browser authentication](source/auth.rst), and [API tokens](source/api_token.rst).
- See [contributing](source/contrib.rst) and the [historical roadmap](source/roadmap_updates.rst) for background.

## Build and validate the documentation

From `blackdagger/docs/` in a Python 3.12 environment with the pinned dependencies installed:

```sh
python -m pip install -r requirements.txt
make check
```

To test the documented CLI and API examples against a compiled host binary:

```sh
make -C .. blackdagger
make check-examples
```

To verify all 13 workspace Markdown files, local links, heading anchors, 30 library templates, and all 64 archived legacy file digests across sibling repositories:

```sh
make check-workspace
```

For the local illustrated Sphinx HTML package (`build_private.py`, `package_guide.py`, `check_browser.cjs`) and interactive architecture map (`blackdagger/acceptance/map.cjs`), keep generated HTML, archives, screenshots, and binaries outside version control.
