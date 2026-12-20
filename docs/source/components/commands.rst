Unified CLI, configuration and workflow terminal
================================================

Use the **CLI** in an operating system terminal to launch BlackDagger
(``blackdagger start-all``), manage configuration, validate workflows, or
inspect workspace summaries. Use **Terminal** in the browser to operate on
workflows. Use **Diagnostics** on an attempt for quick status checks. Open
:doc:`system-terminal` to watch read-only GoTTY telemetry and manage active
admin sessions. None of these browser panels launch a host OS shell. See
:doc:`../cli` for the legacy Unix Classic executable (``blackdagger-classic``).

Choose a panel
--------------

.. list-table::
   :header-rows: 1
   :widths: 25 36 39

   * - Panel
     - Who can open it
     - Typical task
   * - **Terminal**
     - Maintainer or Admin, sidebar
     - Use one of 17 workflow commands to select a workflow, inspect steps, or start a saved revision.
   * - **Diagnostics**
     - Maintainer or Admin, selected attempt
     - Read health or a masked summary with six fixed controls.
   * - **System Terminal**
     - Dedicated Admin (automatic in ``start-all``) or authenticated operator when enabled
     - Run an admin-gated interactive **Host Shell** (PTY/ConPTY), follow read-only GoTTY process metrics, revoke sessions/shells, and review sanitized audit logs.

A Blackcart container uses the same unified binary and controls. Its runtime
measurements describe the application process inside the container. OS
administration remains separate from all three panels.

Unified CLI
-----------

The unified command form is ``blackdagger [command] [flags]`` (flags work
either before or after the command; ``bin/management`` is kept as an identical
alias, and on Windows use ``.\blackdagger.exe``). Running bare ``blackdagger``
with no command starts standard server mode for backward compatibility.

.. list-table::
   :header-rows: 1
   :widths: 35 65

   * - Command
     - Purpose
   * - ``start-all`` (alias ``up``)
     - **Zero-config launch**: creates workspace, ``blackdagger.yaml``, distinct
       mode-``0600`` ``secrets/{operator,admin,mcp}.key``, AI client snippets in
       ``clients/``, enables System Terminal + 17-tool HTTP MCP, picks a free
       port (``8080``–``8090``), and prints a single-use 2-minute bootstrap URL.
   * - ``server``
     - Start the web UI and API server explicitly without auto-provisioning new
       credentials (respects ``blackdagger.yaml``, env vars, and flags).
   * - ``init``
     - Provision workspace, ``blackdagger.yaml``, private keys, and client
       snippets without starting the HTTP listener.
   * - ``config``
     - Print effective resolved configuration as JSON with secret contents
       omitted (reports only whether each secret file is present).
   * - ``version``
     - Print the unified release string (``3.0.0-local``).
   * - ``validate FILE``
     - Statically validate one portable definition and its local imports.
       Returns JSON with a code, error location, or ordered steps.
   * - ``summary``
     - Read the existing Alpha workspace as schema-2 JSON without starting a
       server. Examine ``partial`` before using the items.
   * - ``quality REPORT``
     - Read a local JSON or supported SARIF report and return a quality
       decision. See :doc:`review` for formats and exit codes.
   * - ``mcp``
     - Start the stdio MCP server (4 read tools by default; up to 6 with
       ``-mcp-scopes evidence,inventory``). See :doc:`mcp`.
   * - ``import-v1 SNAPSHOT MAP``
     - Import explicitly mapped Classic records into a fresh workspace. See
       :doc:`storage`.
   * - ``stage-update PACKAGE SIGNATURE``
     - Check a detached Ed25519 signature and stage a candidate for human
       review. See :doc:`verification`.
   * - ``help``
     - Print concise command, flag, configuration, and environment reference.

.. code-block:: console

   $ ./bin/blackdagger start-all
   $ ./bin/blackdagger start-all --port 9090 --base /local/
   $ ./bin/blackdagger init --data "Demo Workspace" --port 9091
   $ ./bin/blackdagger config --data "Demo Workspace"
   $ ./bin/blackdagger validate internal/management/web/review.yaml
   $ ./bin/blackdagger summary --data "Demo Workspace"

Configuration precedence and ``blackdagger.yaml``
-------------------------------------------------

BlackDagger works out of the box with zero configuration and merges optional
settings in strict priority order:

.. code-block:: text

   CLI flags  >  BLACKDAGGER_* env vars  >  blackdagger.yaml  >  Built-in defaults

``blackdagger start-all`` and ``blackdagger init`` create a human-readable
``blackdagger.yaml`` inside your workspace directory (or pass ``--config FILE``
to load a custom file). Administrators can also edit safe workspace preferences
directly in the browser under **Connections → Workspace configuration**:

.. code-block:: yaml

   version: 3
   data: /path/to/workspace
   port: 8080
   base: /
   open_browser: true
   viewer: false
   system_terminal: true
   host_shell: true
   admin_user: admin
   access_file: /path/to/workspace/secrets/operator.key
   admin_access_file: /path/to/workspace/secrets/admin.key
   mcp:
     enabled: true
     key_file: /path/to/workspace/secrets/mcp.key
     review: true
     scopes:
       - evidence
       - inventory
       - docs

Supported ``BLACKDAGGER_*`` environment overrides include ``BLACKDAGGER_DATA``,
``BLACKDAGGER_CONFIG``, ``BLACKDAGGER_PORT``, ``BLACKDAGGER_BASE``,
``BLACKDAGGER_NO_BROWSER``, ``BLACKDAGGER_VIEWER``, ``BLACKDAGGER_GOTTY_ENABLED``,
``BLACKDAGGER_HOST_SHELL``, ``BLACKDAGGER_ACCESS_FILE``, ``BLACKDAGGER_ADMIN_ACCESS_FILE``,
``BLACKDAGGER_ADMIN_USER``, ``BLACKDAGGER_MCP_ENABLED``,
``BLACKDAGGER_MCP_KEY_FILE``, ``BLACKDAGGER_MCP_REVIEW``, and
``BLACKDAGGER_MCP_SCOPES``.

Server options
--------------

.. list-table::
   :header-rows: 1
   :widths: 33 67

   * - Flag
     - Effect
   * - ``-data DIR``
     - Select the workspace (default ``~/.blackdagger/workspace``).
   * - ``-config FILE``
     - Load settings from a specific ``blackdagger.yaml`` path.
   * - ``-port NUMBER``
     - Listen on port ``8080`` by default (``0`` chooses an ephemeral port). In
       ``start-all``, omitting ``-port`` automatically falls back across
       ``8080``–``8090`` before choosing an OS port; an explicit occupied port
       fails fast with exit code ``5``.
   * - ``-base /local/``
     - Prefix the web UI, v2 API, and optional HTTP MCP endpoint (default ``/``).
       Must begin and end with ``/``.
   * - ``-no-browser``
     - Print the address and suppress automatic desktop browser launch.
   * - ``-viewer``
     - Restrict this browser instance to read-only project summaries.
   * - ``-access-file FILE``
     - Require a password for operator browser access (mode ``0600``, single
       high-entropy line of at least 32 characters).
   * - ``-admin-access-file FILE``
     - Enable dedicated administrator separation with a distinct mode-``0600``
       credential file (default username ``admin``, configurable via
       ``-admin-user``).
   * - ``-mcp-key-file FILE``
     - Enable local HTTP MCP with a dedicated bearer key distinct from browser
       and admin credentials.
   * - ``-mcp-scopes LIST``
     - Comma-separated opt-in read scopes: ``evidence``, ``inventory``, ``docs``.
   * - ``-mcp-review``
     - Enable human-reviewed MCP proposals and apply tools.
   * - ``-host-shell`` / ``-no-host-shell``
     - Explicitly enable the admin-only interactive Host Shell (PTY/ConPTY) in
       standard mode, or disable it in ``start-all`` mode (also toggleable live
       under **Connections → Workspace configuration**). Always disabled in
       ``-container`` and ``-viewer`` modes.
   * - ``-no-mcp`` / ``-no-system-terminal`` / ``-no-review``
     - Opt out of individual modules during ``start-all`` while keeping the
       rest of zero-config startup intact.
   * - ``-container``
     - Used by the minimal scratch container image to read mounted secrets and
       listen inside the container. Leave ``-container`` to the image.

Use owner-only files of at most 256 bytes for local credentials—never place
secret contents on a command line. HTTP MCP is refused in viewer and container
modes.

For normal startup, clean shutdown returns ``0``. Invalid input or an
unavailable workspace returns ``2``. A locked workspace returns ``4`` and a
listener bind failure returns ``5``. Check the printed diagnostic alongside the
exit code. The ``quality`` command uses its own decision codes.

Browser Terminal
----------------

Open **Terminal** as a maintainer or admin. Select an existing workflow with
``use ID`` or create a private example with ``new``. A command in the side list
fills the input; press Enter to submit. Replace ``ID`` and ``RUN`` with actual
identifiers (brackets mean the run ID is optional).

.. list-table::
   :header-rows: 1
   :widths: 35 65

   * - Command
     - What happens
   * - ``help``, ``system``, ``actions``
     - List commands, show platform and uptime, or list the local action catalog.
   * - ``ls``, ``use ID``
     - List up to 100 workflows or select one by ID. Use Dashboard for later pages.
   * - ``new``
     - Create and select a five-step review example without starting it.
   * - ``show``, ``steps``, ``validate``
     - Inspect the saved YAML, ordered steps, or validation result.
   * - ``edit``, ``wiki``
     - Open the editor or the selected workflow's runbook.
   * - ``start``, ``retry RUN``
     - Run the saved revision or retry its latest eligible failed attempt.
       Use **Inspect attempt** for operator decisions.
   * - ``history``, ``logs [RUN]``, ``timing [RUN]``
     - List recent attempts, read masked lines, or inspect step durations.
       Without a run ID the latter commands select the latest attempt.
   * - ``clear``
     - Empty the displayed buffer and command history. Saved runs remain intact.

Up and Down recall up to 50 entries. ``Ctrl+L`` clears the display. The buffer
holds up to 200 lines. Leaving the view, five idle minutes, or thirty total
minutes ends the console session. Command chaining and shell syntax are
unsupported. Keep secrets out of definitions and commands.

Run diagnostics
---------------

Open an attempt and choose **Diagnostics**. The fixed operations are
**Help**, **Version**, **Health**, **Status**, **Summary**, and **Clear**.
Status and Summary use the selected run. Escape closes the dialog. Use
:doc:`management` for the graph, recorded source, and masked output.
