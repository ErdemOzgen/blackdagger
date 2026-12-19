Classic command line
====================

Use ``bin/blackdagger`` on Linux or macOS for existing DAG files. The
standalone Windows EXE uses the :doc:`components/commands` command set.
Check ``bin/blackdagger --help`` and ``bin/blackdagger COMMAND --help``
for the installed version.

Services
--------

.. list-table::
   :header-rows: 1
   :widths: 32 68

   * - Command
     - Behavior
   * - ``server``
     - Serve the classic browser and :doc:`rest`. Does not start the scheduler.
   * - ``scheduler``
     - Run scheduled jobs from the configured DAG directory.
   * - ``start-all``
     - Start the server and scheduler together. A listener startup failure
       must be resolved before scheduled work can start.
   * - ``version``
     - Print the classic binary version.

Use ``--config FILE`` to specify a classic configuration. The repository
options ``--check`` and ``--keep`` are mutually exclusive. Leave them unset
in a local workspace. Protect edited files before any synchronization.

Set ``--dags`` to the reviewed DAG directory. The web commands accept
``--host`` and ``--port``. On a private workstation, a separate local
port allows the classic UI and portable management to coexist.

.. code-block:: console

   $ bin/blackdagger version
   $ bin/blackdagger server --host 127.0.0.1 --port 8081 --dags demo-dags

Use an existing, dedicated directory. Open ``http://127.0.0.1:8081/``.
Review :doc:`config` and the configured credentials before starting.
Initial repository pulls are skipped by default.

Working with reviewed DAGs
--------------------------

.. list-table::
   :header-rows: 1
   :widths: 42 58

   * - Command form
     - Purpose
   * - ``dry [--params VALUES] FILE``
     - Perform a classic dry run. Review the file, imports and environment first.
   * - ``start [--params VALUES] FILE``
     - Execute the DAG using the classic engine.
   * - ``status [FILE]``
     - Inspect the selected DAG or all DAGs.
   * - ``stop [FILE]``, ``restart [FILE]``
     - Operate on a specific DAG. Omitting the path can affect every DAG.
   * - ``retry --req REQUEST_ID FILE``
     - Retry using a classic request ID from history.
   * - ``import-template FILE EXPECTED_SHA256 WORKSPACE``
     - Stage a validated portable definition for manual review.
       See :doc:`components/blackdagger-yamls`.
   * - ``pull``
     - Explicit repository synchronization for the classic installation.
       It requires separately reviewed sources. The offline library does
       not use this command.

For schedules, dependencies and callbacks see :doc:`scheduler`,
:doc:`yaml_format` and :doc:`executors`. Use :doc:`web_interface` to read
the status and logs for a specific request.
