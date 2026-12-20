System Terminal
===============

Select **System Terminal** in the BlackDagger sidebar to access both an
**admin-gated interactive host shell** (native Unix PTY on macOS/Linux, native
Windows ConPTY on Windows 11 x64) and live read-only GoTTY process telemetry
plus session/audit administration—all inside the existing dark theme with zero
external page redirects. For workflow operations, see :doc:`commands`.

What each tab provides
----------------------

* **Host Shell** (Admin-only, auto-enabled in ``blackdagger start-all``, opt-in
  via ``--host-shell`` / ``BLACKDAGGER_HOST_SHELL=true`` / ``host_shell: true``,
  and toggleable live in **Connections → Workspace configuration**): Opens a
  real interactive shell (``$SHELL`` / ``zsh`` / ``bash`` / ``sh`` on Unix;
  ``powershell.exe`` / ``cmd.exe`` on Windows) inside a built-in zero-CDN
  ANSI/xterm-256color web terminal with TrueColor, alternate screen buffer
  (``vim``, ``top``, ``less``), resize sync (``TIOCSWINSZ`` / ConPTY),
  copy/paste, and Unicode/IME support. Always forced **off** in ``-container``
  and ``-viewer`` modes.
* **All output / Runtime / Workflows** (GoTTY telemetry): Live read-only process
  metrics (platform, uptime, Go heap, goroutines, GC cycles, and workflow state
  counts) arriving every two seconds over an authenticated same-origin SSE
  stream.
* **Administration**: Displays active security posture, explicit permission
  chips, **Active host shells** with one-click remote **Terminate** /
  **Terminate all shells**, active browser sessions with remote revocation,
  recent workflow runs with a direct **Masked output** jump, and the sanitized
  administrative audit trail.
* Times are UTC. A new sample arrives every two seconds. **Follow** keeps
  the newest lines in view. Turn it off to read earlier lines. The panel
  keeps up to 200 lines in memory, including filtered lines.
* **Pause** closes the stream and leaves the displayed lines in place.
  **Resume** requests fresh data. There is no replay of the missing interval.
  **Clear** removes the displayed buffer without affecting run history.
* A dropped stream clears the displayed data. Use **Reconnect** after
  checking the login. Each stream connection lasts up to five minutes. The
  application accepts up to eight concurrent streams.

Dedicated administrator role and session policy
-----------------------------------------------

Portable management supports strict separation between regular operators
(``maintainer``) and dedicated administrators (``admin``):

* Supply ``-admin-access-file`` with a separate owner-only (mode ``0600``)
  single-line credential file of at least 32 characters, distinct from both
  ``-access-file`` and ``-mcp-key-file``. Use ``-admin-user`` to customize
  the admin username (default ``admin``). In containers, mount the separate
  secret at ``/run/secrets/admin_access``.
* When ``-admin-access-file`` is active, operator sessions (``maintainer``)
  lose access to ``system-terminal`` and ``admin/*`` routes (returning 403/404)
  and do not see **System Terminal** in navigation. Only an authenticated
  ``admin`` session receives the ``system-terminal``, ``admin.sessions`` and
  ``admin.audit`` permissions and displays ``Alpha / Admin`` in the top bar.
* Admin browser sessions enforce shorter lifetimes than regular operator
  sessions: **30 minutes maximum lifetime** and **5 minutes idle timeout**.
  Passive SSE telemetry ticks do not extend the idle deadline.
* Every browser session is assigned an opaque handle (``S-...``) for audit
  logging and remote revocation. Terminating a session clears its server-side
  grant immediately and closes active event streams on the next tick.

Classic server also supports optional dedicated administrator credentials via
``BLACKDAGGER_ADMIN_USERNAME`` and ``BLACKDAGGER_ADMIN_PASSWORD`` alongside
Basic authentication. When set, ``/system-terminal`` requires the dedicated
admin credentials, denies regular operator credentials with ``403 Forbidden``,
and records every allow/deny decision to
``<BLACKDAGGER_ADMIN_LOG_DIR>/system-terminal-audit.jsonl``.

Enable the panel
----------------

**Zero-config launch (``blackdagger start-all``)**: Running
``blackdagger start-all`` enables **System Terminal** automatically, generates
distinct owner-only (mode ``0600``) credentials under ``secrets/operator.key``
and ``secrets/admin.key``, prints a single-use 2-minute loopback bootstrap URL
to land straight in **Alpha / Admin**, and persists ``system_terminal: true``
in ``blackdagger.yaml``. Disable it anytime via
``blackdagger start-all --no-system-terminal`` or **Connections → Workspace
configuration**.

**Manual flag mode**: Without ``start-all`` or ``blackdagger.yaml``, the
feature is off by default. Set ``BLACKDAGGER_GOTTY_ENABLED=true`` in
the server process environment and restart the appropriate application.
Use a private access file with a unique, single-line password of at least
32 characters. On Unix only the owner may have access to the file.
On Windows restrict file access to the account running the application.

.. list-table::
   :header-rows: 1

   * - Edition
     - Required access
     - Where to look
   * - Unified ``start-all``
     - Automatic (auto-provisions ``secrets/operator.key`` + ``secrets/admin.key`` and 2-minute bootstrap URL)
     - Sidebar below **Terminal** (``Alpha / Admin``)
   * - Unified manual flags
     - Start with ``-access-file access.local`` (and optionally ``-admin-access-file admin.local`` for dedicated admin separation)
     - Sidebar below **Terminal**
   * - Classic
     - Use browser Basic authentication on loopback or with TLS (optionally separate ``BLACKDAGGER_ADMIN_USERNAME`` / ``BLACKDAGGER_ADMIN_PASSWORD``)
     - Select the **local** node and look below **Timeline**
   * - Blackcart
     - Use the management access secret (and optional ``/run/secrets/admin_access``) with the Compose override
     - Same sidebar as portable management

For a local management build with dedicated administrator separation, run these
commands from the BlackDagger repository after preparing both mode-0600 files.

.. code-block:: console

   $ make blackdagger
   $ BLACKDAGGER_GOTTY_ENABLED=true ./bin/blackdagger \
       -access-file access.local -admin-access-file admin.local -admin-user admin

For the Windows executable in a private test directory, use PowerShell with
either ``start-all`` or explicit access files.

.. code-block:: powershell

   .\blackdagger.exe start-all
   # Or explicit flag mode:
   $env:BLACKDAGGER_GOTTY_ENABLED = "true"
   .\blackdagger.exe -access-file access.local -admin-access-file admin.local

For containers, provide a matching Linux management binary to the build
context and follow :doc:`../docker-compose`. Add the override to the same
Compose project for both build and startup. From the Blackcart repository
use the following files. In BlackDagger the base filename ends in ``.yaml``.

.. code-block:: console

   $ docker compose -f docker-compose.yml -f docker-compose.system-terminal.yml config --quiet
   $ docker compose -f docker-compose.yml -f docker-compose.system-terminal.yml build
   $ docker compose -f docker-compose.yml -f docker-compose.system-terminal.yml up --pull never

To disable the panel, remove the flag or omit the override, restart the
service and refresh the browser. Preserve the workspace volume. The old
external console URL setting has no effect.

Check a session
---------------

#. Open a workflow, select **System Terminal** and check for a timestamp.
   Confirm that the browser stays on the same origin and in the same tab.
#. Select **Pause**, wait for two sample intervals and check that the
   buffer stays unchanged. **Resume** should show a fresh UTC timestamp.
#. Use **Clear** and press **Escape**. Reopen the workflow and verify
   that history is unchanged. For logs, open the attempt in
   :doc:`management`. For workflow commands, use :doc:`commands`.

If the control is missing, see :doc:`../faq`. The two editions have
different authentication and measurement scopes. Keep the feature
disabled if you cannot restrict the credential to the intended operator.

Transport and access
--------------------

BlackDagger embeds the GoTTY WebTTY package from
``github.com/yudai/gotty`` at ``v2.0.0-alpha.3+incompatible``.
Its output source is a fixed set of measurements. The browser decodes
WebTTY output frames over an authenticated same-origin event stream.
The license is available at ``gotty-license.txt`` relative to the application
base path. No separate daemon, iframe, host socket, terminal port, shell
process or keyboard transport is used.

The portable service checks the original browser grant, role permissions,
idle/absolute deadlines and project on every sample. Viewers, Web Kit
extensions, MCP clients, unauthenticated demo sessions and (when
``-admin-access-file`` is active) non-admin maintainers cannot open the stream
or access ``admin/*`` routes. The portable audit log records every access and
revocation decision with the subject and opaque session handle. Workflow names,
IDs, YAML, logs, environment variables and credentials are excluded from the
telemetry stream.

Dependency assessment
---------------------

``github.com/yudai/gotty`` at ``v2.0.0-alpha.3+incompatible`` is a prerelease,
unmaintained upstream dependency. BlackDagger currently confines its usage to
the pure-Go WebTTY frame encoder over a read-only SSE transport without exposing
GoTTY's HTTP server, WebSocket upgrader or PTY runner. Any future expansion of
the terminal subsystem should replace this prerelease dependency with a
maintained encoder or standard server-sent event framing.

Host Shell security architecture & operational boundaries
---------------------------------------------------------

Because an interactive host shell operates with the local OS user's privileges,
BlackDagger enforces strict layered controls whenever **Host Shell** is enabled:

#. **Dedicated ``admin`` role only**: When ``-admin-access-file`` is active
   (always provisioned automatically in ``blackdagger start-all``), only the
   ``admin`` role receives the ``host-shell`` permission. Regular operators
   (``maintainer``), viewers, Web Kit extensions, and MCP/AI clients are
   unconditionally refused on ``api/v2/admin/shell/*`` and
   ``api/v2/admin/shells/*``.
#. **CSWSH / CSRF protection**: Opening a shell requires a same-origin
   ``POST api/v2/admin/shell/ticket`` call that mints a single-use, 30-second
   ticket bound to the caller's exact session key and role. The WebSocket
   upgrade (``GET api/v2/admin/shell/ws?ticket=...``) verifies both strict
   same-origin ``Origin`` matching and constant-time single-use ticket
   consumption.
#. **Bounded sessions & clean process-group termination**: At most **4**
   concurrent host shells may run. Each shell is bound to its parent admin
   session (30m max / 5m idle) and monitored by a 2-second watchdog. Closing
   the tab, logging out, revoking the session, toggling **Interactive host
   shell** off in **Connections**, hitting an idle/absolute deadline, or
   clicking **Terminate** immediately terminates the entire process group
   (``SIGHUP`` + ``SIGKILL`` on Unix; ``TerminateProcess`` +
   ``ClosePseudoConsole`` on Windows) so no orphan processes remain.
#. **Sanitized audit trail**: Every ticket, open, close, and termination event
   is written to ``audit.jsonl`` with subject and opaque handles (``S-...``,
   ``SH-...``) without logging passwords or raw command transcripts.
#. **Container & loopback isolation**: Host Shell is unconditionally disabled
   in ``-container`` and ``-viewer`` profiles and binds strictly to IPv4
   loopback (``127.0.0.1``). If exposing BlackDagger beyond loopback in a
   future multi-host deployment, front it with phishing-resistant MFA /
   WebAuthn, mandatory TLS, and an isolated least-privilege host broker.
