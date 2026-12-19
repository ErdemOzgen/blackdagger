BlackDagger documentation
=========================

Choose a workspace
------------------

**Portable management** runs a local workspace with a browser interface.
Use it to edit workflows, inspect attempts, keep runbooks and review evidence.
Start with :doc:`platforms`, then :doc:`quickstart` for a calculation that
runs offline.

**Classic BlackDagger** runs and schedules existing DAG files on Linux and
macOS. Start with :doc:`cli` and :doc:`web_interface`. The two editions
share dashboard controls and use separate storage and execution engines.

.. list-table::
   :header-rows: 1
   :widths: 41 59

   * - I want to
     - Open
   * - Identify a build or check feature coverage
     - :doc:`components/build-matrix`
   * - Install or change platforms
     - :doc:`installation`, :doc:`docker-compose`, :doc:`components/verification`
   * - Create and debug a workflow
     - :doc:`components/blackdagger-yamls` and :doc:`components/management`
   * - Compare the nine examples with their expected output
     - :doc:`components/workflow-collections`
   * - Find a command or API
     - :doc:`components/commands`, :doc:`components/api`, :doc:`rest`
   * - Connect a client
     - :doc:`components/mcp` or :doc:`components/web-kit`
   * - Watch live GoTTY output
     - :doc:`components/system-terminal`
   * - Check a package or report
     - :doc:`components/blackcart`, :doc:`components/github-infra`, :doc:`components/review`
   * - Recover a workspace
     - :doc:`components/storage` and :doc:`faq`

.. toctree::
   :maxdepth: 1
   :caption: Start here
   :hidden:

   platforms
   installation
   quickstart
   framework-intro

.. toctree::
   :maxdepth: 2
   :caption: Portable management
   :hidden:

   components/index

.. toctree::
   :maxdepth: 1
   :caption: Containers
   :hidden:

   docker
   docker-compose

.. toctree::
   :maxdepth: 1
   :caption: Classic server and scheduler
   :hidden:

   cli
   web_interface
   rest
   yaml_format
   examples
   advanced
   executors
   scheduler
   email
   config
   remote
   auth
   api_token

.. toctree::
   :maxdepth: 1
   :caption: Reference
   :hidden:

   faq
   contrib
   roadmap_updates
