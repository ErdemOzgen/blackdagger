Portable API and access
=======================

The portable UI uses the relative prefix ``api/v2/`` on its own origin.
With ``-base /local/``, health is at ``/local/api/v2/health``. Use the
printed numeric loopback address, including the port. The classic server
has a separate :doc:`../rest`. For a programmatic read without a browser
session, use :doc:`commands` or :doc:`mcp`.

Who can see what?
-----------------

.. list-table::
   :header-rows: 1
   :widths: 27 46 27

   * - Access
     - Data and operations
     - Lifetime
   * - Dedicated admin browser
     - All maintainer operations plus System Terminal, active session visibility,
       remote session revocation (``admin/sessions``) and sanitized audit review
       (``admin/audit``). Enabled with ``-admin-access-file``.
     - 30m max lifetime / 5m idle timeout (SSE ticks do not extend idle)
   * - Maintainer browser
     - Summaries, definitions, local execution, operator decisions,
       masked output, reports, Wiki, Connections, Terminal and Diagnostics.
       System Terminal is included only when ``-admin-access-file`` is unset.
     - Browser session up to eight hours
   * - Viewer browser
     - Project summaries, readiness and event sequence
     - Up to eight hours
   * - Paired Web Kit
     - Summary reads with its own grant. Recording in the bundled demo
       has a separate consent flow.
     - Up to eight hours, revocation, worker loss or server restart
   * - Stdio MCP
     - Four summary tools for the local project (plus optional ``evidence`` and ``inventory`` scopes)
     - One hour per process session
   * - HTTP MCP
     - Nine read tools including Wiki text, up to five opt-in scoped read tools
       (``-mcp-scopes evidence,inventory,docs``) and three human-reviewed
       proposal/apply tools (``-mcp-review``). Refused on all admin routes.
     - Dedicated key. Proposals expire after five minutes.

A default desktop launch assumes a trusted local user and grants maintainer
access. For browser authentication supply ``-access-file`` and, to separate
privileged administration from day-to-day workflow operations, also supply
``-admin-access-file`` (with optional ``-admin-user``, default ``admin``). The
browser receives an HttpOnly, SameSite Strict session cookie at the configured
base. Browser writes use same-origin JSON requests. A pairing code lasts two
minutes and can be consumed once. Revoking Web Kit access does not stop an
independent MCP client. The HTTP MCP endpoint rejects browser origins, cookies
and extension grants. It uses its own bearer key and is strictly denied on
``admin/*`` and ``system-terminal``.

Read endpoints
--------------

These are GET requests relative to the v2 prefix. Open the following paths
in the already authenticated browser session for a new workspace.

.. code-block:: text

   /local/api/v2/health
   /local/api/v2/workflows?limit=10
   /local/api/v2/history?workflowId=demo

Health returns ``ready``, ``canManage``, ``canAdmin``, ``adminSeparated``,
``role``, ``subject``, ``permissions``, ``version`` and ``projectId``.
Use ``run?workflowId=ID&runId=RUN`` for one attempt (which also returns
``parentRunId``, ``childRunIds`` and ``totalAttempts``). A list result contains
``schema``, ``items``, ``counts``, ``partial`` and an optional ``next``.
For example, a fresh workspace with no runs can return the following page.

.. code-block:: json

   {
     "schema": 2,
     "items": [{
       "projectId": "Alpha", "workflowId": "demo", "attempt": 0,
       "revision": 1, "state": "idle", "source": "definition",
       "observedAt": "0001-01-01T00:00:00Z",
       "stale": false, "partial": false, "suspended": false
     }],
     "counts": {"idle": 1}, "partial": false
   }

* Authorization applies before counting or pagination. The optional
  ``projectId`` must match the session. A workflow ID remains stable when
  its display name changes.
* ``workflows`` reports the current definition revision. ``history``
  lists the selected workflow's attempts newest first. A specific run
  carries the revision it used. A retry increments ``attempt`` and stores
  ``parentRunId``.
* Counts cover all authorized rows before the ``state`` filter. The default
  page limit is 100. Use 1 through 100. Pass ``next`` back unchanged as
  ``cursor`` with the same project, workflow and filter. If the cursor is
  invalid, start over from the first page.
* An idle workflow has no run ID. Its zero timestamp means no observation.
  Saved states include ``running``, ``waiting``, ``succeeded``, ``failed``
  and ``cancelled``. A missing fresh observation for a running record
  produces ``unknown``, ``stale`` and a last known state of ``running``.
* ``source`` distinguishes definition, history and live data. Read
  ``observedAt`` with that source. A partial list may omit invalid records.
  Avoid inferring a failure or a deletion from missing data.

``events`` returns a sequence snapshot. Request ``text/event-stream`` for
sequence notifications. Re-read the authorized data when a sequence changes.
A gap or a reconnect requires a fresh read. The stream rechecks its grant.

Maintainer routes
-----------------

The following paths describe the operations used by the local UI. Query
parameters scope the selected workflow and run. Use the built-in screens
to supply revisions, review decisions and confirmation.

.. list-table::
   :header-rows: 1
   :widths: 23 32 45

   * - Area
     - GET
     - POST
   * - Workflow
     - ``library``, ``definition`` (includes ``revisions`` history)
     - ``create``, ``new-review``, ``validate``, ``save``
   * - Attempt
     - ``inspect``, ``output`` (supports ``offset``, ``q``, ``step``)
     - ``start``, ``decision`` (accepts optional ``note``)
   * - Runbooks and console
     - ``wiki``, ``wiki-pages``, ``wiki-page``, ``system``
     - ``wiki-save``, ``wiki-page-save``, ``console``
   * - Evidence and metadata
     - ``inventory``, ``reports``, ``sources``, ``analysis``
     - ``import``, ``analyze``, ``steer``
   * - Connections & config
     - ``connections``, ``reviews``, ``config``
     - ``code``, ``revoke``, ``review``, ``logout``, ``config`` (admin-only when separated)
   * - Administration (admin role)
     - ``bootstrap?token=...`` (single-use 2m unlock), ``admin/sessions``, ``admin/audit``, ``system-terminal``, ``admin/shell/ws`` (WebSocket PTY)
     - ``admin/sessions/revoke``, ``admin/shell/ticket`` (single-use 30s WS ticket), ``admin/shells/terminate``

When launched via ``blackdagger start-all``, the CLI prints a single-use,
2-minute loopback URL pointing to ``GET api/v2/bootstrap?token=...``. Visiting
that URL once validates the token in constant time, mints an ``HttpOnly;
SameSite=Strict`` browser cookie bound to an admin session (enforcing 30m max /
5m idle expiry), records an audit event, and redirects (``303 See Other``) to
the clean base URL so the token never remains in browser history. Reusing or
guessing a token returns ``401 Unauthorized``.

``GET api/v2/config`` returns sanitized workspace configuration (port, base
path, feature flags, scopes, and boolean presence flags for credential files—
never returning secret contents or arbitrary host filesystem paths).
``POST api/v2/config`` validates and atomically persists safe workspace
preferences to ``blackdagger.yaml`` while preserving existing secret file
paths on disk; writes require ``admin`` access when admin separation is active
and are strictly refused for viewers, Web Kit extensions, and MCP clients.

When :doc:`system-terminal` is configured, authorized administrators (or
authenticated maintainers when ``-admin-access-file`` is not configured) see
``systemTerminal: true`` and ``canAdmin: true`` in health. A GET to
``system-terminal`` with ``Accept: text/event-stream`` returns GoTTY output
frames over the current browser session. Commands, query parameters, bodies and
upgrades are rejected. ``GET admin/sessions`` lists active browser sessions with
opaque handles (``S-...``), roles, subjects and idle/absolute expiry timestamps;
``POST admin/sessions/revoke`` terminates a specific handle, all other sessions
(``mode: "others"``) or the caller's own session (``mode: "self"``);
``GET admin/audit`` returns recent sanitized JSONL audit records.

The extension uses the separate ``pair`` exchange to redeem a code.
``output`` accepts a nonnegative ``offset`` and optional ``q`` (case-insensitive
cross-page text filter) or ``step`` (exact step-name cross-page filter). Every
line is masked **before** filtering so secrets cannot be probed via search; the
response includes ``lines``, ``total``, ``matchedTotal``, ``offset``,
``hasPrev`` and ``hasNext``. ``inspect`` may contain a private YAML snapshot.
Do not copy raw responses into shared reports.

Check HTTP status before decoding JSON. A 400 can indicate an invalid cursor,
limit or offset. A 404 can mean a missing or inaccessible resource. A 409
requires a new read before retrying an edit or decision. A 503 can indicate
a workspace or audit failure. If a write times out, check history and revision
before repeating it.
