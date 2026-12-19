.. _REST API:

Classic REST API v1
===================

The classic server uses ``/api/v1`` by default. The contract is
``api.v1.yaml`` at the repository root. Portable management has its own
:doc:`components/api`. Use only a server and node you administer. The
classic browser and API share :doc:`auth` and :doc:`api_token` settings.

Read operations
---------------

Send ``Accept: application/json``. The following paths are relative to the
configured v1 API prefix.

.. list-table::
   :header-rows: 1
   :widths: 32 68

   * - Request
     - Inputs and result
   * - ``GET /dags``
     - Optional ``page``, ``limit``, ``searchName`` and ``searchTag``.
       Inspect ``DAGs``, ``PageCount``, ``HasError`` and ``Errors``.
   * - ``GET /dags/{dagId}``
     - Select ``tab`` from ``status``, ``spec``, ``history``, ``log`` or
       ``scheduler-log``. Supply ``file`` and ``step`` for the selected log
       when needed. Treat definitions and log content as private.
   * - ``GET /search``
     - Required ``q`` string. Returns matches across DAGs.
   * - ``GET /tags``
     - List tags available for filtering.

For example, on a server with a reviewed DAG named ``example``, the browser
can request the following paths.

.. code-block:: text

   /api/v1/dags?page=1&limit=10
   /api/v1/dags/example?tab=spec
   /api/v1/dags/example?tab=history
   /api/v1/search?q=example
   /api/v1/tags

Use the identifier returned by the server, encoded as one path segment.
Select a configured node using ``remoteNode`` where supported. The default
is the local node. A successful response may still contain per-DAG errors.
Inspect those before treating the returned collection as complete.

Changes
-------

Use the classic web controls for interactive changes. Existing API clients
should send JSON bodies according to ``api.v1.yaml`` and check the response
before changing their displayed state.

* ``POST /dags`` creates a file using action ``new`` and a name in ``value``.
* ``POST /dags/{dagId}`` accepts ``start``, ``suspend``, ``stop``, ``retry``,
  ``mark-success``, ``mark-failed``, ``save`` and ``rename``. The body
  uses ``action`` and applicable fields ``value``, ``requestId``, ``step``
  or ``params``. Check the request ID before retrying or correcting a step.
* ``DELETE /dags/{dagId}`` removes a definition. Confirm the selected node
  and preserve a separate backup.

An unavailable live status does not establish that the job failed.
Check history before repeating a request after a timeout.
