<p align="center">
  <img src="./assets/images/blackdaggerReadme.png" width="180" alt="BlackDagger">
</p>

<h1 align="center">BlackDagger v3</h1>

<p align="center">
  <strong>One binary. One command. Zero manual setup.</strong><br>
  Self-contained workflow automation, human approval gates, runbooks, scoped MCP for AI clients, and role-separated administration in a single local executable.
</p>

<p align="center">
  <a href="docs/README.md">Documentation</a> ·
  <a href="docs/source/installation.rst">Quick Start</a> ·
  <a href="docs/source/platforms.rst">Platforms</a> ·
  <a href="docs/source/components/commands.rst">CLI &amp; Config</a> ·
  <a href="docs/source/components/mcp.rst">MCP &amp; AI</a> ·
  <a href="docs/source/components/build-matrix.rst">Verified Builds</a> ·
  <a href="docs/source/faq.rst">Troubleshooting</a>
</p>

---

## Launch in 10 Seconds

BlackDagger **3.0** unifies the entire experience into **one portable binary** (`blackdagger` on macOS/Linux, `blackdagger.exe` on Windows 11 x64) with the dark web UI, bundled Inter fonts, 30 offline workflow templates, interactive Admin Host Shell + GoTTY System Terminal, and 17-tool MCP server built right in.

```sh
make blackdagger
./bin/blackdagger start-all
```

> **Windows 11 x64 (PowerShell):** Verify the SHA-256 sidecar first, then run `.\blackdagger.exe start-all`.

### What `blackdagger start-all` does automatically

- **Creates your workspace and config**: Initializes `~/.blackdagger/workspace` with a clean, editable `blackdagger.yaml`.
- **Generates role-separated keys**: Creates three distinct owner-only (`0600`) high-entropy keys under `secrets/` (`operator.key`, `admin.key`, `mcp.key`).
- **Turns on every module cleanly**: Enables **System Terminal** (admin-only interactive **Host Shell** via native PTY/ConPTY + read-only GoTTY telemetry + session/audit administration) and authenticated **HTTP MCP** with all 17 scoped tools (`evidence,inventory,docs` + human-reviewed proposals).
- **Writes ready-to-use AI client configs**: Generates `clients/claude-mcp.json`, `clients/generic-mcp.json`, `clients/codex-setup.sh`, and `clients/codex-setup.ps1` using `${BD_MCP_TOKEN}` (raw secrets are never written into JSON).
- **Picks a free local port & signs you in**: Automatically finds an open loopback port (`8080`–`8090`), prints a single-use 2-minute bootstrap URL, and lands your browser straight into **Alpha / Admin** without a password prompt while keeping every unauthenticated request locked behind `401`.

---

## Simple by Default. Configurable Whenever You Want.

Prefer custom ports, custom paths, or minimal profiles? Every setting can be changed **in the browser** or **from files and flags**, always following one clear precedence chain:

```text
CLI flags  >  BLACKDAGGER_* env vars  >  blackdagger.yaml  >  Built-in defaults
```

- **In the UI**: Open **Connections → Workspace configuration** to edit port, base path, System Terminal, HTTP MCP, MCP review, and read scopes, then click **Save configuration** to write `blackdagger.yaml` atomically.
- **From the CLI**: Flags work before or after any subcommand:

```sh
./bin/blackdagger start-all --data "My Workspace" --port 9090 --base /local/
./bin/blackdagger start-all --no-mcp --no-browser
./bin/blackdagger init --data "Team Workspace" --port 9091
./bin/blackdagger config --data "Team Workspace"
```

See the [Unified CLI & Configuration Reference](docs/source/components/commands.rst) for the complete `blackdagger.yaml` schema and all `BLACKDAGGER_*` overrides.

---

## Built for Real Operations

### Visual Workflows, Approvals & Error Investigation
- **30 verified offline templates**: 10 templates per collection (`default`, `cart`, `devsecops`) covering calculations, conditional routing, state handoff, artifact I/O, human change approvals, SBOM/signature/drift/rollback checks, and Go/Java/JS/Python/SCA-SAST quality playbooks—backed by 16 built-in offline actions and custom typed wrappers. Legacy Classic files live cleanly under `legacy-archive/` in each collection repo.
- **Versioned editor & interactive graph**: Compare up to **20 saved revisions** side-by-side and load any previous revision cleanly, inspect a zoomable dependency graph with explicit sequential execution notes, and jump directly from any step error or remediation hint to its highlighted lines via **Locate step in YAML**.
- **Human approval gates**: Pause on `human.task` steps, record SSE-safe **Decision notes** stamped with actor and UTC timestamp, and trace bidirectional retry chains (**Previous attempt** ↔ **Next retry**).
- **Scalable history & masked-first search**: Cursor-paginate past 100+ runs with state filters and search across all log pages safely—every line is masked *before* matching so redacted secrets can never be probed.
- **Multi-page Project Wiki**: Author both workflow-linked runbooks and folder-grouped project runbooks (e.g., `operations/incident`) with up to **50 retained revisions**.

### Dedicated Administrator Role, Interactive Host Shell & System Terminal
- **Admin-only interactive Web Shell (PTY / ConPTY)**: Run a real interactive terminal for the local host (`zsh`/`bash`/`sh` on macOS/Linux; ConPTY `powershell.exe`/`cmd.exe` on Windows 11 x64) right inside **System Terminal** with a built-in zero-CDN ANSI/256-color/TrueColor emulator, alternate buffer (`vim`, `top`, `less`), resize sync, and copy/paste. Auto-enabled in `blackdagger start-all` and toggleable live in **Connections → Workspace configuration** (or via `--no-host-shell` / `--host-shell`).
- **Hardened security boundaries**: Strictly limited to dedicated `admin` sessions (30m max / 5m idle; operators, viewers, Web Kit, and MCP are always refused), protected by strict same-origin + single-use 30-second WebSocket tickets (CSWSH prevention), capped at 4 concurrent shells, cleaned up immediately via process-group `SIGKILL` on close/revoke/shutdown, audited in `audit.jsonl`, and unconditionally disabled in `-container` mode.
- **Live telemetry & session governance**: Switch seamlessly between **Host Shell**, read-only GoTTY **Telemetry**, and **Administration** (active host shells and browser sessions with one-click **Terminate**, explicit permissions, sanitized audit trail, and direct jumps to masked run output) without leaving BlackDagger. See [System Terminal](docs/source/components/system-terminal.rst).

### Scoped MCP for OpenAI Codex, Claude Code & Any MCP Client
- **Standards-compliant interoperability**: Verified offline with real OpenAI Codex CLI, Claude Code CLI, and generic MCP clients across protocol versions `2024-11-05` through `2025-11-25`, complete with tool titles, behavioral annotations, and copyable **Generic MCP (JSON)** snippets.
- **Granular read scopes & human-reviewed changes**: Start with 4 stdio tools or 9 default HTTP read tools, add `evidence,inventory,docs` (`compare_reports`, `get_tool_inventory`, `list_wiki_pages`, `get_wiki_page`, `validate_workflow`), and pair with `-mcp-review` for human-approved proposals (17 tools total).
- **AI vs. Admin wall**: MCP bearer tokens are unconditionally refused on all `api/v2/admin/*`, `api/v2/system-terminal`, and `api/v2/config` endpoints.

---

## Try Your First Run

Once `blackdagger start-all` opens your browser:

1. Open **Library → Change approval → Use template** (or **Response times** for a fast calculation), validate the graph, and click **Start**.
2. When the `human.task` gate pauses, add a short **Decision note** and choose **Approve**, **Reject**, or **Stop**.
3. Click any node in the zoomable graph to inspect **Step details**, highlight its lines in **YAML**, or search **Masked output** across all pages.
4. Open **System Terminal → Administration** to inspect active sessions and sanitized audit logs, or open **Connections** to adjust workspace settings and inspect all 17 active MCP tools.

Continue with the [Quick Start Walkthrough](docs/source/quickstart.rst), [Run Inspector Guide](docs/source/components/management.rst), and [30 Verified Templates](docs/source/components/workflow-collections.rst).

---

## Choose the Right Console

| Panel | Who can open it | What it does |
| --- | --- | --- |
| [Terminal](docs/source/components/commands.rst) | Maintainer or Admin | 17 workflow commands (`ls`, `use ID`, `steps`, `start`, `logs`, `wiki`, and more) inside the browser. |
| [Diagnostics](docs/source/components/commands.rst#run-diagnostics) | Maintainer or Admin (on a run) | 6 fixed inspection controls: Help, Version, Health, Status, Summary, and Clear. |
| [System Terminal](docs/source/components/system-terminal.rst) | Dedicated Admin (auto-enabled in `start-all`) | Admin-only interactive **Host Shell** (PTY/ConPTY, live toggle in Connections), read-only GoTTY telemetry, session/shell termination, sanitized audit log, and masked-output jump. |

---

## The BlackDagger Ecosystem

| Module | What it provides | Guide |
| --- | --- | --- |
| **BlackDagger Core** (`3.0.0-local`) | Unified single binary (`blackdagger` / `blackdagger.exe`), dark web UI, API v2, workflow engine, Wiki, System Terminal, and MCP. | [Setup & Operations](MANAGEMENT.md) |
| **Workflow Collections** (`flow/*`) | 30 verified offline templates (10 each across `default`, `cart`, and `devsecops`) plus static audits of 64 legacy YAML files archived under `legacy-archive/`. | [Collections](docs/source/components/workflow-collections.rst) |
| **Blackcart** | Hardened non-root (`UID 65532`) scratch Docker packaging and offline SHA-256 package inventory verification. | [Blackcart](docs/source/components/blackcart.rst) · [Compose](docs/source/docker-compose.rst) |
| **Web Kit** (`2.4.2`) | Optional Manifest V3 Chromium companion for paired read-only status popups and approval-gated local demo replay. | [Web Kit](docs/source/components/web-kit.rst) |
| **GitHub Infra** | Tamper-evident passive archive of 30 retired workflow definitions with offline governance verification. | [GitHub Infra](docs/source/components/github-infra.rst) |
| **Evidence & Assistant** | Offline JSON/SARIF report comparison, quality gates, and deterministic local review under a shared budget. | [Review & Quality](docs/source/components/review.rst) |

---

## Platform Support & Legacy Classic Mode

| Platform | Binary | Verified Scope (`3.0.0-local`) |
| --- | --- | --- |
| **macOS** | `bin/blackdagger` (`bin/management` alias) | ARM64 host Go `-race`, CLI smoke/contracts/examples, real Codex & Claude Code MCP. Intel Mac unverified. |
| **Linux & Docker** | `blackdagger-linux` / non-root scratch image | ARM64 isolated Docker suite (21 workflows / 127 checks, 33 integration checks, `start-all`, ecosystem, operations, System Terminal, navigation, Compose overlays). AMD64 needs a separate run. |
| **Windows 11 x64** | Standalone `blackdagger.exe` | Unsigned cross-build (`COMPILED_ONLY`). PE32+, SHA-256, CycloneDX SBOM, and 27 embedded assets verified. Native checks (`W02`, `W05`, `W06`) and 11 owner manual checks remain open. |

**Need legacy Classic DAGs on Unix?** Build the opt-in Classic binary with `make build-classic` (`bin/blackdagger-classic server`) to keep existing [Classic CLI](docs/source/cli.rst), [web interface](docs/source/web_interface.rst), [API v1](docs/source/rest.rst), [executors](docs/source/executors.rst), and [scheduler](docs/source/scheduler.rst) workflows running, or [selectively import Classic history](docs/source/components/storage.rst) into your unified v3 workspace.

---

## Verification, History & License

- Review [Verification & Recovery](docs/source/components/verification.rst), [Build & Feature Matrix](docs/source/components/build-matrix.rst), and [Contributing](docs/source/contrib.rst).
- Earlier Classic walkthrough videos cover [installation](https://www.youtube.com/watch?v=GnFJlfEfxSk), [usage](https://www.youtube.com/watch?v=ezeudtCWI3w), and [DAG creation](https://www.youtube.com/watch?v=1oVbahg1R5I) (note that unified v3 menus and zero-config launch supersede those older steps).
- Featured at Black Hat Arsenal [USA 2024](https://www.blackhat.com/us-24/arsenal/schedule/index.html#blackdagger-39274), [SecTor 2024](https://www.blackhat.com/sector/2024/arsenal/schedule/index.html#blackdagger-40889), [Europe 2024](https://www.blackhat.com/eu-24/arsenal/schedule/index.html#blackdagger-41344), and [Asia 2025](https://www.blackhat.com/asia-25/arsenal/schedule/index.html#blackdagger-43296).
- Originally forked from [Dagu](https://github.com/dagu-dev/dagu). Licensed under the [GNU GPLv3](LICENSE.md).
