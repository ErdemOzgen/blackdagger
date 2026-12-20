# BlackDagger v3 · Operations, Configuration & Hardening Guide

BlackDagger **3.0.0-local** consolidates local workflow automation, inspection, runbooks, scoped MCP, and administration into a single cross-platform binary (`bin/blackdagger`, with `bin/management` kept as an identical alias and `blackdagger.exe` for Windows 11 x64). It requires no external images, remote installers, schedulers, or host shell daemons.

## Quick Build & Launch

Build with Go 1.27.5 and cached dependencies, then start everything with zero manual setup:

```sh
make blackdagger
./bin/blackdagger start-all
```

- **Zero-config startup (`start-all` / `up`)** initializes your workspace (`~/.blackdagger/workspace` by default), writes `blackdagger.yaml`, generates three distinct mode-`0600` keys under `secrets/` (`operator.key`, `admin.key`, `mcp.key`), writes ready-to-use AI client snippets under `clients/` (`claude-mcp.json`, `generic-mcp.json`, `codex-setup.sh`, `codex-setup.ps1`), enables System Terminal and 17-tool HTTP MCP, picks a free loopback port (`8080`–`8090`), and prints a single-use 2-minute loopback bootstrap URL (`/api/v2/bootstrap?token=...`) so your browser signs straight into **Alpha / Admin** while unauthenticated requests remain protected with `401`.
- **Full configurability**: Override anything via **Connections → Workspace configuration** in the browser, by editing `blackdagger.yaml`, through `BLACKDAGGER_*` environment variables, or by passing CLI flags before or after any subcommand (`blackdagger init`, `blackdagger config`, `blackdagger start-all --port 9090 --base /local/`). Precedence is `CLI > Env > blackdagger.yaml > Built-in defaults`.
- **Standalone assets**: The embedded UI uses browser-native ES modules, bundled Inter fonts, and assets locked in `internal/management/web.lock.json` (run `python3 -B acceptance/build.py lock` only after reviewing deliberate asset changes). Use `make windows-management` to generate an unsigned Windows 11 x64 test candidate in a fresh output directory.

## Offline Docker & Blackcart Deployment

The hardened container profile runs only the unified Linux binary (`make linux-management` with matching `GOARCH`, copied to `blackdagger-linux` in `blackcart` when building there).

1. Provision a unique single-line secret (at least 32 characters) in `access.local` outside version control, readable only by the owner and container service UID (`65532`).
2. Run `docker compose build` followed by `docker compose up --pull never`.
3. Runtime data lives exclusively in the persistent `/data` volume (definitions, history, suspension flags, inventory)—never inside image layers. Retired terminal and publisher profiles stay disabled.

### Credential Rotation & Restore Checklist

When rotating credentials or migrating from earlier releases:

1. Stop previous services and snapshot `/data` separately from credentials and grants.
2. Generate fresh operator, admin, and MCP secrets; rotate any legacy terminal, notification, or API tokens with their issuers.
3. Start the new container or binary and confirm that new credentials return `200`, retired credentials return `401`, and prior sessions are expired.
4. Rehearse restore into a fresh volume with current credentials kept outside the backup—never restore credential files alongside workflow history. Keep the prior snapshot and matching binary intact for rollback.

## Dedicated Admin Role, Interactive Host Shell & System Terminal

Enable [System Terminal](docs/source/components/system-terminal.rst) automatically via `blackdagger start-all` (which also enables the admin-only interactive **Host Shell** via native Unix PTY / Windows ConPTY; toggle live anytime in **Connections → Workspace configuration** or pass `--no-host-shell`), or explicitly in manual mode with `BLACKDAGGER_GOTTY_ENABLED=true`, optional `-host-shell`, `-access-file access.local`, and `-admin-access-file admin.local` (distinct mode-`0600` files of at least 32 characters; optional `-admin-user admin`). In containers (`-container`), Host Shell is unconditionally disabled and read-only GoTTY telemetry runs with `/run/secrets/admin_access`.

- Admin browser sessions enforce **30m max lifetime** and **5m idle timeout** (passive telemetry ticks never extend idle time; active shell keystrokes extend idle time up to the 30m ceiling).
- **Host Shell** requires strict same-origin + single-use 30-second WebSocket tickets (`POST api/v2/admin/shell/ticket` → `GET api/v2/admin/shell/ws`), caps concurrent shells at 4, terminates entire process groups on close/revoke/shutdown, logs lifecycle events to `audit.jsonl`, and unconditionally blocks operators, viewers, Web Kit, and MCP clients.
- The integrated **Administration** tab shows active security posture, explicit permission chips, active host shells and browser sessions with remote **Terminate**, sanitized audit logs, and direct jumps to masked run output.

## Workflows, Controls & Scoped MCP

- **Library & Editor**: Ships [30 verified offline templates](docs/source/components/blackdagger-yamls.rst) across `default`, `cart`, and `devsecops` (10 per collection: 9 cross-edition `jq` + 21 multi-action portable templates) backed by [16 built-in actions](docs/source/components/blackdagger-yamls.rst#structured-steps). Compare up to 20 saved revisions in **Version history**, validate statically (`blackdagger validate sample.yaml`), inspect zoomable graphs and error remediation hints, record SSE-safe decision notes on `human.task` approvals, and author workflow or folder-grouped project runbooks (50 revisions) in **Wiki**. See the [operator guide](docs/source/components/management.rst#inspect-a-run).
- **Browser Consoles**: Use [Terminal](docs/source/components/commands.rst) for 17 workflow commands and **Diagnostics** on any run for 6 fixed controls (Help, Version, Health, Status, Summary, Clear). Neither accepts host OS commands.
- **MCP Integration**: Run `blackdagger summary` for model-free schema-2 JSON, `blackdagger mcp` for stdio MCP, or use authenticated HTTP MCP (auto-enabled with all 17 tools in `start-all`, or opt-in via `-mcp-key-file`, `-mcp-scopes evidence,inventory,docs`, and `-mcp-review`). See [Codex, Claude Code & MCP](docs/source/components/mcp.rst). MCP bearer tokens are always denied on `admin/*`, `system-terminal`, and `config` routes.

## API v2, Migration & Offline Update Staging

- **API v2**: Served under `<base>/api/v2/` (`health`, `workflows`, `history`, `run`, `bootstrap`, `config`, `admin/*`, `events`). Cursor pagination handles 101+ workflows and runs; masked-first cross-page log search masks every line before matching; same-origin SSE streams carry sequence numbers only and enforce active grants on every tick. See [Portable API v2](docs/source/components/api.rst).
- **Classic Snapshot Import**: Import reviewed Classic history into an empty workspace with `blackdagger -data "New Workspace" import-v1 snapshot map.json` using an explicit mapping file (for example `[{"workflowId":"w-1","history":"data/example","flag":"suspend/example.suspend"}]`). Source bytes are never modified, and credentials, commands, and raw logs are excluded by default. See the [migration field table](docs/source/components/storage.rst#what-survives-a-classic-import).
- **Signed Offline Update Staging**: Provision a trusted Base64 Ed25519 public key in `trusted-update.pub` and run `blackdagger -data "Demo Workspace" stage-update package.bin signature.bin`. Verified bytes are staged as `candidate.pending` for human review while leaving the running binary untouched.

## Cross-Platform Portability

The unified entry point (`./cmd/management`) has zero runtime dependency on `os/exec`, `net/smtp`, `internal/scheduler`, Unix sockets, or POSIX process groups. It uses fixed portable filenames, cross-platform file locking, and desktop browser launch support. Native Windows runtime checks (paths, ACLs, locking, rollback) and the 11 manual owner UAT cases remain tracked openly in the [verified build matrix](docs/source/components/build-matrix.rst).
