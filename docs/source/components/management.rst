BlackDagger management
======================

The server and portable editions share **Dashboard**, workflow filters, the ID
lookup and the responsive menu. On small screens use the button next to the
BlackDagger logo to open the menu. The portable edition uses a local project
in the top bar. The server edition has a node selector and separate DAG actions.
A read-only session only exposes the workspace pages allowed for that role.

Read the dashboard
------------------

The four status cards filter successful, failed, running and canceled workflows.
**All** clears the filter. **Unknown** shows workflows with unavailable status.
The count of workflows that have never run appears next to the filters.

On the server, **Timeline** shows today's activity. In the portable edition,
the chart groups the latest observations on the current page by time. A number
above the dots counts the workflows in that interval. Hover over the group for
its UTC range and the count per state. Check the row for the exact time and source.
An observation timestamp alone cannot tell you how long a run took.

Run a local workflow
--------------------

After :doc:`../installation`, open **Library** and choose **Response times**.
**Use template** creates a new copy with a fresh workflow ID and revision 1.
Check the graph and YAML before selecting **Start**. The sample reports six values,
a minimum of 73 and a maximum of 112. Compare your run with :doc:`blackdagger-yamls`.

Editing the name updates the YAML. **Validate** checks dependencies without saving
or running the workflow and shows field-level remediation hints alongside a
collapsible **Portable action reference** listing all 16 built-in offline actions.
A cycle points to a dependency field. Resolve the error and save the revision
before starting. After a conflict, reopen the saved version and reconcile your
edit. A name change preserves the workflow ID.

Each saved revision is recorded in **Version history** (up to 20 revisions per
workflow, with actor and source metadata). Choose any earlier revision in the
editor dropdown to inspect a side-by-side diff against the current draft and
optionally load it back into the editor before saving a new revision.

Find a run
----------

* **Dashboard** counts authorized workflows across all pages. Choose **Failed** or
  **Unknown**, enter a workflow ID directly, or follow **Next page**.
* **History** paginates all attempts beyond 100 using **First page** and
  **Next page** links (encoded in the URL hash ``#workflow/<id>/<state>/<cursor>``),
  with state filter chips (**All**, **Successful**, **Failed**, **Waiting**,
  **Running**, **Canceled**, **Unknown**) and retry badges. **Activity** shows
  the current page relative to the total attempt count (for example,
  ``Showing 100 of 105 attempts``).
* For the latest failed run on the current revision of an active workflow,
  **Retry** creates a new attempt. **Previous attempt** opens its parent and
  **Next retry** jumps forward to child retry attempts. Suspended workflows
  retain their history.
* A missing live observation can produce **unknown**. Check the last known state,
  source and UTC time. Refresh after the source recovers.
* **Masked output** paginates with **Previous 100 lines** and **Next 100 lines**,
  displays the active line range, and provides **Search all pages** backed by
  server-side masked-first filtering (every line is masked before matching so
  redacted secrets can never be discovered by search). Clicking a step in the
  graph or timing chart isolates its output even when it lies on another page.
  **Copy visible lines** copies the visible text. The same-origin **Diagnostics**
  dialog offers Help, Version, Health, Status, Summary and Clear. Close it with
  Escape to clear its contents.

Inspect a run
-------------

In the portable edition, choose **Library → New review workflow** (or one of the
bundled approval templates such as **Change approval** or **Evidence triage gate**).
The editor opens a private copy. Select a node to locate its YAML. Start the
saved revision. When a ``human.task`` step pauses, open the attempt, inspect
the inputs, optionally enter a **Decision note**, and select **Approve**,
**Reject** or **Stop**. Background SSE refreshes preserve your typed note until
you submit it. Approval records the operator actor, decision, masked note and
UTC timestamp on the step trace and continues the stored plan. Rejection fails
the attempt and stopping cancels it.

The interactive **Dependency graph** supports zoom controls (**-**, **100%**,
**+**, **Reset**) and notes that portable execution runs ready steps
sequentially. **Step details** shows the action, dependencies, state, timing,
recorded human decision metadata, and error code with an actionable remediation
hint and a **Locate step in YAML** button that switches directly to the YAML tab
with the step's lines highlighted. Choose a node or timing row to isolate its
masked output. **Run summary** restores all lines. **YAML** shows the source
saved with this attempt. **Editor** opens the current definition, which may have
changed. Older records without a snapshot or timings show an availability
message.

Use **Activity** to switch attempts. Timing bars show measured processing time.
A human wait has its own row and does not inflate active processing time.
Branches in the diagram show dependencies. The portable engine executes
ready steps in sequence. Classic can schedule independent steps concurrently.
For missing history fields, check :doc:`storage`. A missing artifact produces
``NOT_FOUND``. Check its key and the writer on the same run before retrying.

Wiki and Terminal
-----------------

As a maintainer or admin, open **Wiki** to manage both **Workflow runbooks**
(linked to a specific workflow and its live dependency diagram) and
folder-organized **Project pages** (select **New runbook**, assign a folder such
as ``operations/incident`` and a title, and author Markdown with headings, lists
and tables). Both workflow runbooks and project pages retain up to **50
revisions** with actor metadata and optimistic revision conflict detection. Keep
pages under 32 KiB and free of private data. Authorized HTTP MCP clients can
read workflow runbooks (and project pages when the ``docs`` scope is enabled).

**Terminal** opens the workflow console. Use ``ls`` to list workflows,
``use ID`` to select one and ``steps`` to see its dependencies.
See :doc:`commands` for all commands, buffer limits and the distinction
between Terminal and run diagnostics. Use :doc:`system-terminal` for
read-only runtime measurements.

Connections
-----------

Open **Settings → Connections** as a maintainer. The same page contains the
:doc:`web-kit` access controls and :doc:`mcp` setup commands. The interface stays
in English regardless of the browser language. Older links ending in
``#pair`` open this page.
Opening the page creates no grant. **Refresh** checks current grants.

Run **Response times** once. Follow its Web Kit link and compare the workflow
and run IDs with the values from ``get_run_summary``. The API, the local
``summary`` command and MCP apply the same 30-second freshness rule. A running
record with no matching recent observation becomes **unknown**. A completed
record still comes from history.

Access and storage
------------------

Use a private OS account and a dedicated directory. A local desktop launch assumes
a trusted single user. The browser's ``-viewer`` option restricts the session to
summaries. Keep the operating system permissions on the workspace restrictive.
The diagnostic controls require a maintainer browser session.

For browser roles, project permissions, pagination, status freshness and
error handling, see :doc:`api`. See :doc:`storage` before moving classic data
or restoring a workspace. Report comparison and draft review are described
in :doc:`review`.
