<p align="center">
  <img src="./assets/images/blackdaggerReadme.png" width="190" alt="BlackDagger">
</p>

# BlackDagger

Build a workflow, follow a run from its dependency graph to a single step, and keep verifiable evidence for every human decision. BlackDagger provides two editions sharing one consistent dark English interface: **Portable Management** (`2.6.1-local`) and **Classic Server** (`UI 2.0.0`).

[English guide](docs/README.md) · [Installation](docs/source/installation.rst) · [Platforms](docs/source/platforms.rst) · [Troubleshooting](docs/source/faq.rst) · [Build and test coverage](docs/source/components/build-matrix.rst)

## What's New in BlackDagger v3

### Dedicated Administrator Role & System Terminal
- **Role separation across editions**: Portable management adds `-admin-access-file`, `-admin-user`, and container secret `/run/secrets/admin_access` to separate dedicated administrators (`admin`) from day-to-day operators (`maintainer`). Classic server supports optional `BLACKDAGGER_ADMIN_USERNAME` and `BLACKDAGGER_ADMIN_PASSWORD` with sanitized JSONL audit logging (`system-terminal-audit.jsonl`).
- **Session governance & remote revocation**: Admin sessions enforce strict lifetimes (`30m` maximum, `5m` idle timeout without passive SSE extension) and opaque handles (`S-...`). The integrated **Administration** tab inside **System Terminal** exposes explicit permissions, active sessions with **Terminate** / **Revoke other sessions** / **End my session**, sanitized audit logs, and direct jumps to masked run output.
- **Explicit security boundary**: Interactive host OS shell / PTY execution remains disabled by policy, with zero external page redirects. Architectural prerequisites for any future host administration model are documented in [System Terminal](docs/source/components/system-terminal.rst).

### Workflow Management, Inspection & Runbooks
- **15 verified offline templates & 64-file legacy static audit**: Expanded the offline library from 9 integer-array `jq` templates to **15 templates** (5 per collection across `default`, `cart`, and `devsecops`), adding multi-action workflows for config validation, human change approval, release manifest checksums, state migration checks, evidence triage gates, and artifact audits. All 64 historical YAML files are statically audited in `ARCHIVE.md` and remain excluded from Portable execution.
- **Scalable history, masked search & retry lineage**: Cursor-paginated execution history beyond 100 attempts with state filter chips, bidirectional retry navigation (**Previous attempt** and **Next retry**), and server-side **masked-first** cross-page log search (`Search all pages`) that masks every line before matching so redacted secrets can never be probed.
- **Editor, graph, error investigation & approvals**: Workflow revision history (20 revisions with side-by-side diff and load), field-level validation remediation hints, collapsible 16-action reference, zoomable dependency graphs with explicit sequential execution notes, step error remediation hints with **Locate step in YAML**, and SSE-safe human approval **Decision notes** recorded with actor and UTC timestamp.
- **Multi-page folder-organized Project Wiki**: Author workflow-linked runbooks and folder-grouped project runbooks (for example, `operations/incident`) with up to 50 retained revisions.

### Scoped MCP & AI Client Interoperability
- **Standards-compliant client support**: Verified offline with OpenAI Codex, Claude Code, and generic MCP clients across protocol versions `2024-11-05` through `2025-11-25`, complete tool titles and behavioral annotations, and a **Generic MCP (JSON)** template in **Connections**.
- **Opt-in read scopes & human-reviewed proposals**: Pass `-mcp-scopes evidence,inventory,docs` to unlock `compare_reports`, `get_tool_inventory`, `list_wiki_pages`, `get_wiki_page`, and `validate_workflow` alongside the 9 default HTTP read tools and 3 `-mcp-review` human-approval tools (17 tools total).
- **Strict AI vs. admin isolation**: MCP bearer keys are refused on all `api/v2/admin/*` and `api/v2/system-terminal` routes.

## Editions

| Edition | Use it for | Where it runs |
| --- | --- | --- |
| **Portable management** · 2.6.1-local | Local workflows, approvals, multi-page Wiki, evidence, scoped MCP, admin sessions and API v2 | macOS, Linux, local Docker and an unsigned Windows 11 x64 test candidate |
| **Classic server** · UI 2.0.0 | Existing DAG files, CLI, v1 clients, executors, nodes, scheduling and admin-gated System Terminal | Linux and macOS |

The editions keep separate data. Use different ports and workspaces. [Import selected Classic history](docs/source/components/storage.rst) into an empty portable workspace. Keep the matching Classic snapshot for recovery.

## Quick start

On Linux or macOS with Go 1.27.5 and cached dependencies, start a disposable local workspace:

```sh
make management
bin/management -data "Demo Workspace" -port 0 -base /local/
```

To test dedicated admin separation, System Terminal, and scoped HTTP MCP locally (using three distinct mode-`0600` credential files of at least 32 characters each):

```sh
BLACKDAGGER_GOTTY_ENABLED=true bin/management \
  -data "Demo Workspace" -port 8080 -base /local/ \
  -access-file operator.key \
  -admin-access-file admin.key -admin-user admin \
  -mcp-key-file mcp.key -mcp-scopes evidence,inventory,docs -mcp-review
```

Open the printed loopback address. For full production and container setup see [management setup](MANAGEMENT.md).

1. Open **Library → Change approval → Use template** (or **Response times** for a fast integer-array example). Validate the graph, check **Version history** after saving an edit, and choose **Start**.
2. When a `human.task` step pauses, enter an optional **Decision note** and choose **Approve**, **Reject**, or **Stop**.
3. Select a step in the zoomable graph to inspect **Step details**, highlight its lines in **YAML**, or search **Masked output** across all pages.
4. Open **Wiki** to maintain workflow runbooks and folder-organized project runbooks, or open **System Terminal → Administration** as `admin` to review active sessions and audit records.

Continue with the [walkthrough](docs/source/quickstart.rst), [run inspector](docs/source/components/management.rst), [15 sample results](docs/source/components/workflow-collections.rst), and [16 actions and custom wrappers](docs/source/components/blackdagger-yamls.rst).

## Choose the right console

| Panel | Access | Use |
| --- | --- | --- |
| [Terminal](docs/source/components/commands.rst) | Portable maintainer or admin | 17 workflow commands including ``ls``, ``use ID`` and ``steps`` |
| [Diagnostics](docs/source/components/commands.rst#run-diagnostics) | Portable maintainer or admin, selected attempt | Help, Version, Health, Status, Summary and Clear |
| [System Terminal](docs/source/components/system-terminal.rst) | Opt-in dedicated admin (``-admin-access-file`` or Classic ``BLACKDAGGER_ADMIN_*``) or protected maintainer | Embedded read-only GoTTY metrics, active sessions with revocation, sanitized audit trail and masked-output jump |

System Terminal stays in the current page with zero external redirects and no host OS shell. Pause disconnects and Resume starts a fresh stream. Blackcart uses the portable interface.

## Connect the workspace

| Component | Role and limits |
| --- | --- |
| [API v2](docs/source/components/api.rst) | Read authorized workflows, 101+ paginated history, retry lineage, masked-first log search, multi-page Wiki and admin sessions/audit. |
| [Codex, Claude Code and MCP](docs/source/components/mcp.rst) | Choose 4 stdio reads, 9 authenticated HTTP reads, opt-in scopes (``evidence,inventory,docs``) or up to 17 tools with human review. Admin routes are always refused. |
| [Web Kit 2.4.2](docs/source/components/web-kit.rst) | Pair the Chromium status popup. Record and approve a sequence in the packaged local demo. |
| [Blackcart](docs/source/components/blackcart.rst) | Check package metadata or use the minimal [Compose distribution](docs/source/docker-compose.rst). |
| [GitHub Infra](docs/source/components/github-infra.rst) | Inspect existing local results from retired jobs. |
| [Evidence and Assistant](docs/source/components/review.rst) | Compare JSON or SARIF, check quality offline and review three local roles under a shared budget. |

## Keep an existing Classic installation

Use [Classic CLI](docs/source/cli.rst), [web interface](docs/source/web_interface.rst) and [API v1](docs/source/rest.rst). With a prepared build, ``bin/blackdagger server`` starts the UI on loopback. Review the configured DAG directory, [access](docs/source/auth.rst), [configuration](docs/source/config.rst) and [schedule](docs/source/scheduler.rst) before enabling a scheduler.

See [DAG YAML](docs/source/yaml_format.rst), [examples](docs/source/examples.rst), [executors](docs/source/executors.rst), [imports](docs/source/roadmap_features/03_imports.rst), [callbacks](docs/source/roadmap_features/04_lifecycle_callbacks.rst), [notifications](docs/source/email.rst) and [remote nodes](docs/source/remote.rst).

## Verify and contribute

Follow [development](docs/source/contrib.rst) and [verification and rollback](docs/source/components/verification.rst). The Windows EXE contains the management UI. Its native checks and the owner's manual worksheet remain open. Check the full digest before testing.

In a local handoff open ``artifacts/map/index.html``, ``artifacts/pass2/gallery/index.html``, ``artifacts/readme/index.html`` or ``artifacts/guide/index.html`` from the common workspace. The [documentation build](docs/README.md) keeps reviewed screenshots and binary evidence outside source history. The [historical roadmap](docs/source/roadmap_updates.rst) records previous Classic work. [Feature coverage](docs/source/components/build-matrix.rst) distinguishes delivered features from proposals.

## Project history and license

Earlier Classic videos cover [installation](https://www.youtube.com/watch?v=GnFJlfEfxSk), [usage](https://www.youtube.com/watch?v=ezeudtCWI3w) and [DAG creation](https://www.youtube.com/watch?v=1oVbahg1R5I). Menus and setup have changed since those recordings.

BlackDagger appeared at Black Hat Arsenal [USA 2024](https://www.blackhat.com/us-24/arsenal/schedule/index.html#blackdagger-39274), [SecTor 2024](https://www.blackhat.com/sector/2024/arsenal/schedule/index.html#blackdagger-40889), [Europe 2024](https://www.blackhat.com/eu-24/arsenal/schedule/index.html#blackdagger-41344) and [Asia 2025](https://www.blackhat.com/asia-25/arsenal/schedule/index.html#blackdagger-43296).

BlackDagger was forked from [Dagu](https://github.com/dagu-dev/dagu). This project is licensed under the [GNU GPLv3](LICENSE.md).
