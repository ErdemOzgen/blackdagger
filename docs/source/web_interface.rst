Classic web interface
=====================

Start the classic :doc:`cli` server on Linux or macOS. Verify the selected
node in the top bar before editing or starting a DAG. The classic interface
and :doc:`components/management` use the same English navigation, dark
colors and responsive dashboard. Each application has its own data.

To watch GoTTY measurements, enable :doc:`components/system-terminal`,
sign in with Basic authentication and choose the **local** node.
**System Terminal** appears below **Timeline**. It shows the Classic
process only. Changing to a remote node removes that control.

Dashboard and Timeline
----------------------

Status counts include all pages returned by the selected server.
Choose a card to filter the list and **All** to clear it. A workflow with
no runs appears as idle. Open a row or type a workflow ID and press Enter.
**Timeline** shows today's activity. **Manage** opens **DAGs**.

Use the menu button to collapse or expand navigation. On a small screen
navigation starts closed. Escape collapses it and returns focus to the
button. The UI remains in English regardless of the browser language.

For live runtime output choose the local node and open
:doc:`components/system-terminal` in the sidebar. This optional panel
uses your authenticated BlackDagger session and stays on the same page.

Definitions and history
-----------------------

#. Under **DAGs**, narrow the list by name or tag. Check the schedule and
   suspension flag. **Search** finds text in definitions.
#. **New** creates a DAG file. On an existing entry, open **Spec** to
   inspect steps, dependencies and parameters. Review changes in the
   editor before saving. See :doc:`yaml_format`.
#. **Status** shows the graph and current step states. Check the selected
   node and the request ID before using start, stop, retry or a manual status
   correction. Suspension controls scheduling. It does not erase history.
#. Open **History** to choose a past request. Use the step log for that
   step's output and the scheduler log for scheduling information. Treat
   classic logs as private. Portable output masking does not apply here.

Renaming and deleting definitions change files at the selected node.
Keep a backup before making changes and refresh the list after an operation.
See :doc:`remote` for node configuration and :doc:`rest` for the associated
v1 operations. For per-attempt source snapshots, runbooks and the workflow
terminal, use :doc:`components/management`.
