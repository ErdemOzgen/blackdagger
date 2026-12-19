Run and inspect your first workflow
===================================

Start :doc:`installation` with a disposable workspace. Open the printed
URL and check for **API ready**. These exercises use embedded data.

A calculation you can check
---------------------------

#. Open **Library**. Select **Response times** and **Use template**.
   The editor displays a new workflow ID at revision 1. A copy has no runs.
#. Select **Validate**. Check that the graph has three steps. Select **Start**.
#. In **Masked output**, verify six samples, a minimum of 73 and a maximum
   of 112. Select a step to isolate its line. Choose **Run summary** for all lines.
#. Open **History** and select the attempt. Compare the ID, revision and
   status. **YAML** shows the definition recorded with this attempt.
#. Open **Wiki** for that workflow, add a note about the expected range,
   preview it and save. Return to the workflow from the sidebar.

For an independent check, run the summary command against the same directory
from another terminal.

.. code-block:: console

   $ bin/management -data "Demo Workspace" summary

On Windows use ``.\blackdagger.exe`` in place of ``bin/management``.
Find the entry with the workflow ID from the editor. Its run ID and state
should match the browser. The output also includes the original demo.

A decision you can inspect
--------------------------

Choose **Library → New review workflow**. The first two steps count orders
and distinct customers. **validate** depends on both. Start the workflow.
The **release** step waits for your decision and **publish** is pending.

* Choose **Approve** to save an artifact called ``summary`` for this run.
* Choose **Reject** on a fresh attempt to see a failed run. **Retry** links
  the new attempt to its parent on the same revision.
* Choose **Stop** while waiting to cancel. A fresh start creates a separate run.

Inspect the timing rows and the activity strip in :doc:`components/management`.
The example writes only to the local workspace. Try the same exercise through
:doc:`components/commands`.

Already using classic DAGs?
----------------------------

Open :doc:`web_interface`, choose **DAGs**, open a reviewed file and read
**Spec** and **History**. Use :doc:`cli` for the classic command forms.
The :doc:`scheduler` can start jobs automatically. The exercises above do
not require it.
