Platforms and editions
======================

BlackDagger |release| unifies the product around **one portable single binary**
(``blackdagger`` / ``blackdagger.exe``) that runs identically across macOS,
Linux, Docker, and Windows 11 x64. Its embedded dark web UI, 30 offline
templates, versioned editor, multi-page Wiki, Admin-only interactive **Host
Shell** + read-only GoTTY **System Terminal**, and 17-tool scoped **MCP** server
are bundled into that single executable.

For existing Unix operators who depend on legacy shell/cron DAG files, the
**Classic Server** remains available as an opt-in Unix build
(``make build-classic`` → ``bin/blackdagger-classic``).

.. list-table::
   :header-rows: 1
   :widths: 24 40 36

   * - Platform
     - What runs there
     - Verification for |release|
   * - Windows 11 x64
     - Unified standalone ``blackdagger.exe`` with ``start-all``, embedded UI,
       30 offline templates, ConPTY Host Shell + System Terminal, and scoped MCP. Local browser required.
     - Cross-compiled (`COMPILED_ONLY`, `UNSIGNED_TEST_ONLY`). PE32+ format,
       SHA-256, CycloneDX SBOM, and 27 embedded assets parity verified. Native
       checks (W02, W05, W06) and 11 owner manual checks remain open.
   * - macOS
     - Unified ``bin/blackdagger`` (plus optional legacy ``bin/blackdagger-classic``).
     - ARM64 host Go ``-race`` tests, smoke/contracts/examples, and real Codex &
       Claude Code MCP clients verified. Intel Mac runtime unverified.
   * - Linux
     - Unified ``blackdagger-linux`` binary or Linux container (plus optional
       legacy Classic CLI/scheduler).
     - ARM64 unified binary and Chromium verified in isolated offline Docker
       (FLOW-01..21, 33 integration checks, ``start-all``, ecosystem, operations,
       System Terminal, and navigation). Native desktop and AMD64 need separate runs.
   * - Docker on a Linux engine
     - Both ``blackdagger`` and ``blackcart`` package the same unified Linux
       binary in a non-root (`UID 65532`) scratch image.
     - ARM64 container checks cover all 4 layouts, persistent volumes, and both
       Compose overlays. AMD64 build option exists but is unverified here.
   * - Browser
     - Any modern local browser opens the loopback URL. **Web Kit 2.4.2** is an
       optional Chromium Manifest V3 companion.
     - Chromium desktop and narrow 390px viewport tests. Mobile OS, Firefox,
       and Safari remain unverified.

Unified BlackDagger vs. legacy Classic
--------------------------------------

.. list-table::
   :header-rows: 1
   :widths: 22 42 36

   * - Capability
     - Unified BlackDagger (``blackdagger`` · |release|)
     - Legacy Classic (``blackdagger-classic`` · UI 2.0.0)
   * - Launch & config
     - One-command ``blackdagger start-all`` zero-config + ``blackdagger.yaml``,
       ``BLACKDAGGER_*``, CLI flags, and in-app Workspace configuration
     - Manual ``config.yaml``, flags, and environment variables (:doc:`config`)
   * - Workflow authoring
     - 30 offline templates, 16 local actions, typed wrappers, 20-revision
       version history with diff, zoomable dependency graph, static validation
     - :doc:`yaml_format`, parameters, imports, callbacks, and shell/remote :doc:`executors`
   * - Execution & history
     - Manual start, human approval gates with decision notes, bidirectional
       retry lineage, 101+ paginated history, per-step timings
     - CLI/server runs, cron :doc:`scheduler`, sub-workflows, parallel steps
   * - Inspection & admin
     - Recorded YAML, masked-first cross-page search, folder Wiki (50 revisions),
       17-command Terminal, Diagnostics, and dedicated Admin System Terminal
     - Spec, step/scheduler logs, status, history, and optional admin-gated System Terminal
   * - AI & integrations
     - Scoped API v2, stdio & HTTP MCP (up to 17 scoped tools + human review),
       auto-generated client snippets, Web Kit, Blackcart inventory, Assistant
     - REST API v1, remote nodes, log forwarding, and email notifications
   * - Persistence
     - Schema-2 local workspace (``~/.blackdagger/workspace`` or ``--data``)
     - Legacy DAG files, history, suspension flags, and logs

Running both side by side
-------------------------

Use separate ports and data directories—for example, run legacy
``bin/blackdagger-classic server`` on port ``8080`` and start unified
``bin/blackdagger start-all --port 9090`` (or let ``start-all`` automatically
pick ``8081``). Legacy Classic DAGs stay isolated; use :doc:`components/storage`
to selectively import reviewed history into a fresh unified workspace.
