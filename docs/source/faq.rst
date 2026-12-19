Troubleshooting
===============

Portable management
-------------------

**Which terminal lets me start a workflow?**
Use **Terminal** as a portable maintainer. Select the workflow with
``use ID`` and review ``show`` before ``start``. On a run, **Diagnostics**
reads status. **System Terminal** shows measurements and has no command
prompt. See :doc:`components/commands`.

**System Terminal is missing or stopped updating.**
Check the edition, active role and selected node. The server needs
``BLACKDAGGER_GOTTY_ENABLED=true`` at startup. If ``-admin-access-file`` (or
Classic ``BLACKDAGGER_ADMIN_USERNAME`` / ``BLACKDAGGER_ADMIN_PASSWORD``) is
configured, sign in with the dedicated administrator credentials — regular
maintainer/operator sessions intentionally do not see **System Terminal**.
Demo, viewer and MCP access can never open the panel. In Compose, check that
the override was included. **Resume** reconnects after a pause. For a closed
stream check the five-minute idle / 30-minute admin session limits, concurrent
sessions and login before choosing **Reconnect**. See
:doc:`components/system-terminal`.

**The browser did not open.**
Use the numeric loopback URL printed at startup. Opening it manually is
the expected flow on macOS and Linux. Preserve the base prefix, port and
trailing slash. Check :doc:`installation`.

**The program reports PORT_UNAVAILABLE or ALREADY_RUNNING.**
Use ``-port 0`` to choose another port when the listener is occupied.
For a workspace lock, return to its existing process or stop it cleanly.
Changing the port does not free the writer lock. Do not remove the lock
file to force another writer.

**The workspace is unavailable or incompatible.**
Check the data directory, available disk space, permissions and workspace
schema. Stop writers and preserve the original before restoring a copy.
A summary command needs an existing workspace. See :doc:`components/storage`.

**A menu item is missing or the server returns Unavailable.**
Check the edition and role. A viewer cannot edit a definition or inspect
masked output. Reopen the base URL after session expiry. For a denied
extension request, pair the popup again with a fresh code. Check
:doc:`components/api` before changing permissions.

**An edit conflicts, Start is unavailable or retry is missing.**
Reopen the saved revision. A suspended workflow or an active attempt can
block a start. Resolve an outstanding human decision on the run page.
Retry is offered on the latest failed attempt of the active revision.
Do not start a second run to work around an uncertain response.

**Why is an old run missing the graph or source?**
Imported history may lack a step trace, output or a YAML snapshot.
Inspect the protected original. A live outage can show **Unknown** without
changing the saved state. See :doc:`components/management`.

**Why does an MCP client list only four tools?**
That is the default stdio profile. Check the transport, base path, dedicated
key, ``-mcp-scopes`` (``evidence,inventory,docs``) and ``-mcp-review`` flag in
:doc:`components/mcp`. The Web Kit code, browser login and admin credentials
cannot be substituted for an MCP key, and MCP keys are always denied on
administrative routes. After a stale proposal, re-read the target before
requesting another review.

**Why does a report remain unresolved?**
The comparison does not infer a fix when an ID disappears. Compare the
two original sanitized reports. See :doc:`components/review`.

Classic server
--------------

**Where do my DAGs and logs live?**
Check ``BLACKDAGGER_HOME``, any existing legacy directory and the XDG layout
in :doc:`config`. The explicit directory override is ``BLACKDAGGER_DAGS_DIR``.
A portable data path does not configure the classic scheduler.

**Can I edit a linked definition?**
Classic Spec supports linked DAG files. Check the target file's read and
write permissions and its ``.yaml`` or ``.yml`` extension. Use only links
to trusted files. Portable imports have their own directory rules.

**Can the same DAG run twice at once?**
The classic runtime uses a local Unix socket to track a DAG's active
process. It allows one active run for that DAG. Inspect the active request
before retrying. The portable runtime also prevents another start while a
run is active or waiting.

**How long is history kept?**
Classic DAGs default to 30 days through ``histRetentionDays``. This option
does not apply to the portable workspace. Keep a separate backup when
retention matters.
