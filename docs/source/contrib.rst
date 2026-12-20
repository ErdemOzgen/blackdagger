Contribution Guide
===================

Choose the edition affected by your change. The portable management build
embeds its own assets. The classic server embeds a separate frontend build.
See :doc:`framework-intro` for the parts that share data and controls.

Prerequisites
-------------

* The module requires Go 1.26 or later. Portable candidate builds use Go 1.27.5.
* The classic UI uses Node.js and Yarn Classic with the repository lockfile.
* The English manual uses Python 3.12 or newer and the pinned packages in
  ``docs/requirements.txt``. Run ``make -C docs check`` after editing.
* See :doc:`components/verification` for local tests, Docker isolation
  and Windows checks.

Portable management
-------------------

From the repository root, run the following commands with the matching
Go toolchain and the Python documentation environment active.

.. code-block:: console

   $ make management
   $ make -C docs check-examples

Use :doc:`quickstart` to exercise the editor in a disposable workspace.
See :doc:`components/verification` for the application suites. A change to
the embedded assets requires a review of the asset manifest before rebuilding.

Classic development
-------------------

Use ``make build`` for the classic dashboard and CLI. This refreshes the
embedded frontend assets. Use ``make build-ui`` to rebuild only the classic
bundle. Run the server in a separate test environment with a dedicated
``BLACKDAGGER_HOME``. See :doc:`cli` for the server command and
:doc:`config` for directory selection. Run ``make test`` for the classic tests.

For frontend work, the ``yarn start`` command in ``ui/`` serves a development
build on port 8081. Check the production bundle through the classic server
before relying on API, authentication or navigation behavior.

Source map
----------

* ``cmd/management`` and ``internal/management`` contain the portable CLI,
  API, workflow engine, MCP, evidence handling and embedded browser UI.
* ``cmd``, ``internal/config``, ``internal/client`` and ``internal/frontend``
  supply the classic CLI, settings, server actions and API. See ``ui/src``
  for the classic React interface.
* ``internal/dag``, ``internal/agent`` and ``internal/scheduler`` cover classic
  parsing, execution and scheduling. ``internal/persistence`` stores classic
  data. ``internal/logforward`` handles optional forwarding.
* ``schemas`` and ``api.v1.yaml`` describe classic inputs and HTTP requests.
  ``acceptance`` contains local build scripts, integration and browser checks.
  The documentation source lives in ``docs/source``.

Feature Completion Checklist
----------------------------

For every new feature, include these deliverables in the same pull request:

* Update user-facing documentation under ``docs/source``.
* Add at least one runnable example workflow under ``examples``.
* Add or update tests for the new behavior.
