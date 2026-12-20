Run and inspect your first workflow
===================================

Start BlackDagger in one command:

.. code-block:: console

   $ ./bin/blackdagger start-all

On Windows 11 x64, run ``.\blackdagger.exe start-all``. Open the printed
bootstrap URL (or wait for your browser tab to open automatically). Confirm
**API ready** and **Alpha / Admin** in the top bar. All walkthrough exercises
run completely offline using embedded sample data.

1. Run a verifiable calculation
-------------------------------

#. Open **Library**, select **Response times**, and choose **Use template**.
   The editor creates a private copy with its own workflow ID at revision 1.
#. Select **Validate** to verify the three-step graph, then select **Start**.
#. In **Masked output**, verify six samples, a minimum of ``73``, and a
   maximum of ``112``. Click any node in the zoomable graph to isolate that
   step's log lines, or choose **Run summary** to view all lines.
#. Open **History** and select the attempt to verify its ID, revision, and
   recorded **YAML** snapshot.
#. Open **Wiki** to attach a workflow runbook note or create a folder-grouped
   project runbook (for example ``operations/incident``).

Verify the exact same workspace independently from a second terminal:

.. code-block:: console

   $ ./bin/blackdagger summary

On Windows, substitute ``.\blackdagger.exe``. Match the workflow ID, run ID,
and state with the browser view.

2. Test a human approval workflow
---------------------------------

Open **Library → Change approval → Use template** (or **New review workflow**),
save or edit a line to inspect **Version history**, and choose **Start**.
Execution pauses cleanly at the ``human.task`` gate:

* Enter an optional **Decision note** and choose **Approve** to record the
  operator, note, and UTC timestamp on the step trace and publish the artifact.
* Start a fresh run and choose **Reject** to inspect error details, remediation
  hints, **Locate step in YAML**, and bidirectional **Retry** lineage.
* Choose **Stop** while waiting to cancel cleanly.

3. Explore System Terminal and workspace settings
-------------------------------------------------

* Select **System Terminal** in the sidebar to view live read-only GoTTY
  process metrics alongside the **Administration** tab (role boundary,
  permission chips, active sessions with remote revocation, sanitized audit
  records, and direct jumps to masked run output). Press **Escape** to return.
* Select **Connections** to view all 17 active HTTP MCP tools, copy Codex /
  Claude Code / Generic MCP setup snippets, pair Web Kit, or edit
  ``blackdagger.yaml`` right in the **Workspace configuration** card.

Already using legacy Classic DAGs?
----------------------------------

Build ``make build-classic`` to run ``bin/blackdagger-classic server`` on Unix.
Open :doc:`web_interface`, review :doc:`cli` and :doc:`scheduler`, or migrate
selected Classic history into your unified workspace using
:doc:`components/storage`.
