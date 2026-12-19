Workspace files, migration and recovery
=======================================

Choose a dedicated directory with ``-data`` and keep it private. Without
that flag, management adds ``BlackDagger/workspace`` to the OS user
configuration directory. That is normally under ``XDG_CONFIG_HOME`` or
``~/.config`` on Linux, ``~/Library/Application Support`` on macOS and
the roaming application data directory on Windows. The supplied container
uses ``/data`` on a named volume.

What to preserve
----------------

.. list-table::
   :header-rows: 1
   :widths: 37 63

   * - File or directory
     - Contents and handling
   * - ``workspace.json``
     - Schema 2 definitions, run history, recorded source, output, pending
       decisions, workflow state, artifacts, Wiki revisions, reports and tasks.
       Protect the complete file even when the browser masks output.
   * - ``definitions/``
     - Local files for editor imports. Back these up with the workflow.
       A recorded YAML snapshot can still reference an external definition.
   * - ``instance.lock``
     - Operating system lock for the active writer. Stop the instance before
       migration. The presence of a file alone does not identify a live owner.
   * - ``audit.jsonl``
     - Time, role, action class and access decision. Protect it separately
       from a shared evidence export.
   * - ``inventory.json``, ``sources.json``
     - Optional :doc:`blackcart` package metadata and :doc:`github-infra`
       observations. Check their origins before reuse.
   * - ``observation.json``
     - Optional live state. Discard old observations on restore.
   * - ``trusted-update.pub``, ``candidate.pending``
     - Independently provisioned trust key and staged update. Recheck trust
       before using a staged file. See :doc:`verification`.

For local live status, a trusted producer can supply one observation with
``projectId``, ``workflowId``, ``runId``, ``state`` and a UTC ``observedAt``.
The identifiers must match the running record. The timestamp must be less
than 30 seconds old and cannot be in the future. Completed runs remain
historical. The observation file does not start or complete a job.

Move selected classic runs
--------------------------

#. Stop writers. Copy the original DAGs, configuration, history, logs and
   suspension flags into a protected snapshot. Keep credentials separate.
   Make a second copy for the import.
#. Map the real history directory for each DAG to a unique workflow ID.
   Directory names can depend on the original path. Never derive identity
   from the display name alone.
#. Save a mapping file like this one as ``map.json``. All referenced paths
   are relative to the snapshot. Include ``definition`` only for a reviewed,
   self-contained portable definition. Omit it for a history-only import.

.. code-block:: json

   [
     {
       "workflowId": "w-1",
       "history": "data/example",
       "flag": "suspend/example.suspend"
     }
   ]

Choose an unused destination. Do this before the first normal launch there.
An existing ``workspace.json`` blocks import.

.. code-block:: console

   $ bin/management -data "New Workspace" import-v1 snapshot map.json
   $ bin/management -data "New Workspace" summary
   $ bin/management -data "New Workspace" -port 0

Each regular ``.dat`` file supplies its final recorded status. The importer
preserves the request ID as the run ID and orders records by start time,
then by ID. Suspended state follows the presence of the mapped flag.
Imported records start at revision 1 and attempt 1. The importer does not
reconstruct missing retry relationships, timings or raw logs. Duplicate
request IDs, malformed history or an invalid mapped definition stop the import.

Verify the workflow IDs, run counts, latest states and suspension flags against
the snapshot. Keep the original data for investigation and rollback. Use a
new destination for a corrected import.

What survives a Classic import
------------------------------

The mapping file itself is relative to the command's working directory
when given as a relative path. The paths inside it resolve under the
snapshot. For the example above, a file named
``snapshot/data/example/one.dat`` can contain these two complete lines.

.. code-block:: text

   {"RequestID":"run-1","StartedAt":"2026-01-02T03:04:05Z","Status":1}
   {"RequestID":"run-1","StartedAt":"2026-01-02T03:04:05Z","Status":4}

Expect ``IMPORTED`` and a summary for project ``Alpha``, workflow ``w-1``
and run ``run-1`` in state ``succeeded``. Creating the empty file
``snapshot/suspend/example.suspend`` before import sets ``suspended``
to true. Keep each run ID unique across all mapped histories.

.. list-table::
   :header-rows: 1
   :widths: 35 65

   * - Classic field or file
     - Portable result
   * - ``Status``
     - 1 running, 2 failed, 3 cancelled, 4 succeeded. With no fresh
       observation a running record reads as unknown with a last known state.
   * - ``StartedAt``
     - Recorded time for ordering. No finish time, elapsed duration,
       dependency timing or human wait is reconstructed.
   * - Optional ``definition`` in a mapping row
     - The validated portable YAML becomes the current definition.
       It cannot establish the exact source used by an earlier attempt.
   * - Earlier retries, output and artifacts
     - No inferred parent, step trace, log lines or artifact contents.
       Use the protected original for historical investigation.
   * - Classic environment and schedules
     - No scheduler, credential, grant, callback or executor configuration
       is transferred. Changes in either edition stay in that edition.

For ``IMPORT_REJECTED`` check for a pre-existing workspace, duplicate IDs,
missing directories and invalid JSON lines. Check any optional definition
with :doc:`commands` before trying another empty destination. An import
never starts the workflows. Keep the two writers on separate directories.

Back up and restore
-------------------

Stop the writer, keep a protected copy of the workspace and associated files,
and record the application version and binary digest. For rollback, restore
the pre-upgrade copy to another directory with its matching trusted binary.
An earlier writer may discard newer Wiki or decision fields. Keep revoked
grants inactive and pair clients again. Compare results through **History**
and ``summary`` before retiring the previous copy. Preserve the named volume
if stopping Compose. A Linux restore does not verify Windows rollback.
