Installation and first launch
=============================

BlackDagger |release| delivers **one unified executable** (``blackdagger`` on
macOS/Linux, ``blackdagger.exe`` on Windows 11 x64) with its dark web UI,
Inter fonts, 30 offline workflow templates, local action engine, interactive
Admin Host Shell + GoTTY System Terminal, and 17-tool scoped MCP server compiled in. Go, Node, Docker,
Blackcart, Web Kit, and external AI accounts are completely optional at runtime.

Zero-config launch (``start-all``)
----------------------------------

Start everything in a single command—no flags, no environment variables, and
no manual key generation required.

**macOS and Linux**

.. code-block:: console

   $ make blackdagger
   $ ./bin/blackdagger start-all

**Windows 11 x64 (PowerShell)**

Start in the delivered ``windows-amd64`` folder and verify the candidate's
SHA-256 digest before first run (see :doc:`components/verification`).

.. code-block:: powershell

   Get-FileHash .\blackdagger.exe -Algorithm SHA256
   Get-Content .\blackdagger.exe.sha256
   .\blackdagger.exe start-all

When you run ``blackdagger start-all``:

#. **Workspace & starter config**: Creates your local workspace (default
   ``~/.blackdagger/workspace``) and writes a clean, human-editable
   ``blackdagger.yaml``.
#. **Private role-separated credentials**: Automatically generates three
   distinct, owner-only (mode ``0600``) high-entropy keys under ``secrets/``:
   ``operator.key``, ``admin.key``, and ``mcp.key``.
#. **All modules ready**: Enables **System Terminal** (read-only GoTTY
   telemetry plus dedicated administrator session/audit controls; host OS shell
   remains disabled) and **HTTP MCP** with all 17 scoped tools
   (``evidence,inventory,docs`` + human-reviewed proposals).
#. **Ready-to-use AI client snippets**: Writes ``clients/claude-mcp.json``,
   ``clients/generic-mcp.json``, ``clients/codex-setup.sh``, and
   ``clients/codex-setup.ps1`` referencing ``${BD_MCP_TOKEN}`` (never writing
   raw secrets into JSON).
#. **Smart port selection**: Binds on IPv4 loopback (``127.0.0.1``), automatically
   picking the first open port from ``8080``–``8090`` (or an OS-assigned port)
   unless you explicitly pass ``--port``.
#. **Instant one-click sign-in**: Prints a single-use, 2-minute loopback
   bootstrap URL (and opens your default browser automatically on desktop) so
   you land straight into **Alpha / Admin** with zero password prompts while
   keeping every unauthenticated request protected with ``401 Unauthorized``.

Keep the terminal window open while working and press ``Ctrl+C`` to stop
cleanly. Reuse the same workspace on your next launch.

Customizing configuration (optional)
------------------------------------

Zero-config works out of the box, and you can override any setting whenever you
want. Precedence is always:

.. code-block:: text

   CLI flags  >  BLACKDAGGER_* env vars  >  blackdagger.yaml  >  Built-in defaults

* **In the browser**: Open **Settings → Connections → Workspace configuration**
  as an administrator to adjust port, base path, System Terminal, HTTP MCP,
  MCP review, and read scopes, then click **Save configuration** to write
  ``blackdagger.yaml`` atomically.
* **From the CLI**: Use ``blackdagger init --data "My Workspace" --port 9090``
  to scaffold a custom ``blackdagger.yaml`` without starting the server,
  ``blackdagger config`` to print effective settings (with secrets masked), or
  pass flags directly before or after any subcommand:

.. code-block:: console

   $ ./bin/blackdagger start-all --data "Demo Workspace" --port 9090 --base /local/
   $ ./bin/blackdagger start-all --no-mcp --no-browser
   $ ./bin/blackdagger -data "Demo Workspace" -port 0 -base /local/

See :doc:`components/commands` for the full command reference, ``blackdagger.yaml``
schema, exit codes, and environment variables.

Windows 11 x64 candidate notice
-------------------------------

The delivered ``blackdagger.exe`` is an **unsigned test candidate**. Compare
its full SHA-256 against ``blackdagger.exe.sha256`` and the handoff record
before running it. If the digest differs or system policy blocks execution,
stop. Native Windows verification and the 11 manual checks in
``windows-owner.csv`` remain with the owner. See :doc:`components/verification`.

Developer builds
----------------

Run these targets from the ``blackdagger`` repository with Go 1.27.5, cached
dependencies, and Python 3.9+. Building Sphinx HTML documentation requires
Python 3.12+.

.. list-table::
   :header-rows: 1

   * - Target
     - Output
   * - ``make blackdagger`` (or ``make management``)
     - Unified host binary at ``bin/blackdagger`` plus identical alias ``bin/management``.
   * - ``GOARCH=arm64 make linux-management``
     - Unified Linux binary ``blackdagger-linux`` (use ``GOARCH=amd64`` on x64 Docker engines).
   * - ``make windows-management``
     - Standalone unsigned Windows 11 x64 candidate ``blackdagger.exe``, SHA-256 sidecar,
       build metadata, and owner worksheet in a fresh destination directory.
   * - ``make build-classic``
     - Legacy Unix Classic CLI/server/scheduler at ``bin/blackdagger-classic`` (requires
       Node, Yarn, and frontend dependencies for the Classic UI bundle).

For isolated Linux containers, continue with :doc:`docker` and
:doc:`docker-compose`. For legacy Classic DAG files on Unix, run
``bin/blackdagger-classic server`` after reading :doc:`config` and :doc:`cli`.
