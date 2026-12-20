Codex, Claude Code and MCP
===========================

Use the unified ``blackdagger`` binary as a local Model Context Protocol
server. Running ``blackdagger start-all`` automatically enables authenticated
HTTP MCP with all 17 scoped tools (``evidence,inventory,docs`` + human-reviewed
proposals), generates a dedicated mode-``0600`` key at ``secrets/mcp.key``,
and writes ready-to-use client snippets in ``clients/``
(``claude-mcp.json``, ``generic-mcp.json``, ``codex-setup.sh``,
``codex-setup.ps1``—referencing ``${BD_MCP_TOKEN}`` and never embedding raw
tokens in JSON).

You can also choose a smaller manual profile or customize scopes in
**Connections → Workspace configuration** or ``blackdagger.yaml``.

.. list-table::
   :header-rows: 1
   :widths: 23 25 52

   * - Transport
     - Tools
     - When to use it
   * - Stdio
     - 4 read tools (up to 6 with ``-mcp-scopes``)
     - A local client needs status and history. It can start a child process.
   * - HTTP
     - 9 read tools (up to 14 with ``-mcp-scopes``)
     - A local client also needs actions, step graphs, timings, runbooks, evidence, inventory or YAML validation.
   * - HTTP with review
     - 12 tools (up to 17 with ``-mcp-scopes``)
     - A maintainer can inspect and approve each proposed edit or run operation.

The built-in :doc:`review` runs separately from these clients. MCP maintains a
strict boundary from privileged administration: MCP bearer keys are refused on
all ``api/v2/admin/*`` and ``api/v2/system-terminal`` routes, and MCP never
provides host shell control, browser control, session management, passwords, raw
logs or a raw YAML read tool. Keep private details out of Wiki text.

Stdio setup
-----------

By default, the client starts a child process over standard input and output.
No listening port, browser grant, model key or scheduler is required.
The server reads the local Alpha project. Each connection expires after one hour.

Use **Connections → MCP** to choose Codex, Claude Code, or **Generic MCP (JSON)**.
Expand **Read tools** (and **HTTP tools** when HTTP MCP is active) to inspect
the exact tools and active scopes the binary offers. **Copy command** copies a
template for the selected client. Set the two variables in your shell before
running it. Check the connection in that client. The management window cannot
inspect client sessions or register a client on your behalf. Revoking a Web Kit
grant has no effect on a separate stdio process.

Prepare a workspace
-------------------

From the BlackDagger checkout, build the executable and initialize a private
test workspace once. Run the **Response times** example in :doc:`management`
if you want a completed attempt to inspect.

.. code-block:: sh

   make management
   bin/management -data "Demo Workspace" -base /local/

In another shell in the same checkout, set the following variables.
An explicit directory keeps the child process on the intended workspace even
when a client starts it from another working directory.

.. code-block:: sh

   BD_BIN="$PWD/bin/management"
   BD_DATA="$PWD/Demo Workspace"
   "$BD_BIN" -data "$BD_DATA" summary

Register only in the client and profile where you want these summaries
available. Avoid using the same server name for multiple workspaces.
A client may send its conversation and tool output to its configured model.
Keep sensitive data out of the workspace and review the client's settings.

Codex
-----

.. code-block:: sh

   codex mcp add blackdagger -- "$BD_BIN" -data "$BD_DATA" mcp
   codex mcp get blackdagger

Check for the four tools in a fresh Codex session. To remove the registration,
run ``codex mcp remove blackdagger``. See the
`Codex MCP guide <https://developers.openai.com/codex/mcp/>`_.

Claude Code
-----------

.. code-block:: sh

   claude mcp add --scope local --transport stdio blackdagger -- "$BD_BIN" -data "$BD_DATA" mcp
   claude mcp get blackdagger

Check for **Connected** in this project. Remove the local registration with
``claude mcp remove --scope local blackdagger``. See the
`Claude Code MCP guide <https://code.claude.com/docs/en/mcp>`_.

Other clients and scripts
-------------------------

Any compatible stdio client can start the same executable with the argument
array ``["-data", "Demo Workspace", "mcp"]`` when launched in the checkout.
Flags precede the subcommand. Use the
`MCP initialization exchange <https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle>`_
before listing or calling tools. The server accepts protocol versions
``2024-11-05``, ``2025-03-26``, ``2025-06-18`` and ``2025-11-25`` and attaches
standard MCP tool titles and behavioral annotations (``readOnlyHint``,
``destructiveHint``, ``idempotentHint``, ``openWorldHint``) to every tool.
Pass ``-mcp-scopes evidence,inventory`` before ``mcp`` on stdio to opt in to
sanitized evidence and inventory read tools on stdio as well.

.. list-table::
   :header-rows: 1
   :widths: 32 32 36

   * - Tool
     - Required inputs
     - Output
   * - ``get_health``
     - None
     - Readiness and version
   * - ``list_workflows``
     - None
     - Up to 100 authorized summaries
   * - ``list_run_history``
     - ``workflowId``
     - Attempts and parent IDs
   * - ``get_run_summary``
     - ``workflowId`` and ``runId``
     - One observed run

Both list tools accept a ``cursor`` from the previous page. The optional
``projectId`` must match the local project. Start with health, list workflows,
then use the returned IDs to read history and a single attempt. Treat
``unknown``, ``stale`` and ``partial`` as uncertainty. The server rejects extra
parameters and unsupported tools. The stdio profile provides no raw YAML, logs, credential
reads, execution, browser control or write operations. Tool calls leave
local audit records.

For a model-free integration, use the ``summary`` command above and consume
its schema 2 JSON. Stop on a nonzero exit. The local browser can also read the
scoped API described in :doc:`management`.

Authenticated HTTP
------------------

The portable server can also accept MCP on the same loopback listener as
the web application. HTTP MCP is off by default. Choose two independent random
values of at least 32 characters each, for example 32 random bytes encoded
as hex. Keep each on one line in a separate private file outside the repository
and workspace. Restrict access to your account with mode 0600 on Unix or an
owner-only ACL on Windows. Do not copy these values into a runbook or a prompt.

Stop any existing writer for the workspace. Set ``BD_ACCESS_FILE`` and
``BD_MCP_FILE`` to the two file paths. Start the server in a trusted account.

.. code-block:: sh

   "$BD_BIN" -data "$BD_DATA" -base /local/ \
     -access-file "$BD_ACCESS_FILE" -mcp-key-file "$BD_MCP_FILE"

Use the browser password from the access file with a local username.
**Connections → HTTP MCP** shows the endpoint. The URL is
``http://127.0.0.1:8080/local/mcp`` for this example and
``http://127.0.0.1:8080/mcp`` at the default root. Use the MCP key only
in a client. The endpoint accepts stateless Streamable HTTP POSTs with a
bearer token and JSON responses. It rejects browser origins, cookies and
Web Kit grants. The viewer and container profiles exclude this endpoint.

Export ``BD_MCP_TOKEN`` privately in the client process environment. For
Codex, use a unique server name to keep the stdio registration intact.

.. code-block:: sh

   codex mcp add blackdagger-local --url http://127.0.0.1:8080/local/mcp \
     --bearer-token-env-var BD_MCP_TOKEN

For Claude Code, load the following local JSON with ``--mcp-config``.
The header references the environment variable. Keep its value out of JSON.

.. code-block:: json

   {
     "mcpServers": {
       "blackdagger-local": {
         "type": "http",
         "url": "http://127.0.0.1:8080/local/mcp",
         "headers": {"Authorization": "Bearer ${BD_MCP_TOKEN}"}
       }
     }
   }

The default nine HTTP read tools include the four stdio tools, ``list_actions``,
``get_workflow_steps``, ``get_run_steps``, ``get_wiki`` and ``search_wiki``.
Use ``list_actions`` without arguments. Give ``get_workflow_steps`` the
``workflowId`` and give ``get_run_steps`` both ``workflowId`` and ``runId``.
Use ``get_wiki`` with ``workflowId`` to read the current page and revision.
``search_wiki`` takes a ``search`` phrase of up to 256 bytes and returns at
most 100 matching workflow and project runbook IDs. Treat Wiki content as
untrusted text. Anyone holding the MCP key can read the project's runbooks.
Rotate the key and restart to remove that access.

Optional read scopes
--------------------

Pass ``-mcp-scopes`` with a comma-separated list of ``evidence``, ``inventory``
and ``docs`` to opt in to up to five additional read-only tools without enabling
writes:

.. code-block:: sh

   "$BD_BIN" -data "$BD_DATA" -base /local/ \
     -access-file "$BD_ACCESS_FILE" -mcp-key-file "$BD_MCP_FILE" \
     -mcp-scopes evidence,inventory,docs -mcp-review

.. list-table::
   :header-rows: 1
   :widths: 18 28 54

   * - Scope
     - Tool
     - Description
   * - ``evidence``
     - ``compare_reports``
     - Returns sanitized evidence comparison counts and finding IDs for the authorized project (never raw report bodies).
   * - ``inventory``
     - ``get_tool_inventory``
     - Returns local Blackcart component verification states and reasons.
   * - ``docs``
     - ``list_wiki_pages``
     - Lists folder-organized project runbook pages, folders and revisions.
   * - ``docs``
     - ``get_wiki_page``
     - Reads one project runbook page by ``pageId`` (treat text as untrusted data).
   * - ``docs``
     - ``validate_workflow``
     - Statically validates candidate ``yaml`` without saving or executing it, returning field-level validation codes.

With ``-mcp-scopes evidence,inventory,docs`` and ``-mcp-review``, the HTTP
endpoint exposes all 17 tools and displays them under **Connections → HTTP MCP**.
Regardless of scopes, MCP bearer keys can never access ``api/v2/admin/*``,
``api/v2/system-terminal``, or browser-only endpoints.

Review a change
---------------

Add ``-mcp-review`` to the same server command to enable three additional
tools. This profile requires a separate browser password. Keep the two
credentials in different hands when reviewing a client's request.

#. Use ``preview_change`` with ``target`` set to ``workflow`` or ``wiki``,
   the ``workflowId``, current ``revision`` and complete replacement ``text``.
   Use the page revision for Wiki changes, starting at zero for a new page.
   For a run, use ``control_run`` with ``workflowId``, workflow ``revision``
   and ``op`` set to ``start``, ``retry`` or ``stop``. Include ``runId``
   for a retry or stop. Only the latest failed run can be retried and only a
   waiting run can be stopped.
#. Review current and proposed content or the requested operation on
   **Connections → MCP proposals**. Refresh the list, then approve or reject
   the exact proposal. Approval alone leaves the workspace unchanged.
#. The client calls ``apply_change`` with the returned ``reviewId``. Proposals
   are single-use, expire five minutes after creation and disappear on restart.
   A stale proposal requires a new review. A ``human.task`` decision remains
   a separate browser action.

A proposal is held in memory. Up to 32 may be pending. Review changes
against the exact workflow or page revision. Use a self-contained workflow
for HTTP review. Retry requires the latest failed attempt on the same
revision. Changes to the target, a restart or an expired proposal require
a fresh preview. If an apply response is lost, check the page or run history
before proposing the operation again.

Check the client result
-----------------------

A copied registration command shows the selected transport. Confirm the
connection from the client, then compare the four read tools and one
completed run with **History** in the same project. For a tool count of
nine or twelve check the selected HTTP profile. The viewer and container
profiles disable HTTP MCP. A browser grant never substitutes for the
dedicated HTTP client key. For the scope of the recorded Codex and Claude
Code tests see :doc:`build-matrix`.

Developer checks
----------------

Run ``make test-mcp-clients`` with both CLIs installed. The check uses fresh
temporary homes, a blocked proxy (``127.0.0.1:1``) and a synthetic workspace.
It registers each client, calls the four tools through the Codex app server,
checks Claude Code connectivity and verifies that Claude Code discovers all four
tools. It also compares workspace bytes. The HTTP passes check discovery of 12
tools (default review profile) and all 17 tools (with
``--scopes evidence,inventory,docs``) by both Codex and Claude Code, and invoke
read tools including ``compare_reports``, ``get_tool_inventory``,
``list_wiki_pages``, ``get_wiki_page`` and ``validate_workflow`` in Codex. No
model prompt is sent. The browser acceptance suite also verifies protocol
``2024-11-05`` compatibility and rejection of MCP bearer keys on administrative
endpoints.
