BlackDagger documentation
=========================

One binary. One command. Ready out of the box.
----------------------------------------------

**BlackDagger 3.0** ships as a single unified ``blackdagger`` binary across
macOS, Linux, Docker, and Windows 11 x64. Run ``blackdagger start-all`` to
launch a private local workspace with the embedded dark web UI, 15 offline
workflow templates, folder-organized Wiki runbooks, read-only GoTTY **System
Terminal** with dedicated administrator controls, and scoped **MCP** (17 tools)
for OpenAI Codex and Claude Code—with zero manual setup and full configuration
control whenever you want it.

Start with :doc:`installation`, :doc:`quickstart`, and :doc:`platforms`.

For existing Unix deployments that rely on shell/cron DAG files, the legacy
**Classic BlackDagger** server and scheduler remain available as an opt-in
build (``make build-classic`` → ``bin/blackdagger-classic``). See :doc:`cli`
and :doc:`web_interface`.

.. list-table::
   :header-rows: 1
   :widths: 41 59

   * - I want to
     - Open
   * - Launch everything in one command (``start-all``)
     - :doc:`installation`, :doc:`quickstart`
   * - Identify a build or check verified digests
     - :doc:`components/build-matrix`
   * - Configure via ``blackdagger.yaml``, env vars, or UI
     - :doc:`components/commands`, :doc:`components/api`
   * - Create, version, and debug workflows
     - :doc:`components/blackdagger-yamls` and :doc:`components/management`
   * - Compare all 15 offline templates and 64 audited legacy files
     - :doc:`components/workflow-collections`
   * - Connect Codex, Claude Code, or Web Kit
     - :doc:`components/mcp` or :doc:`components/web-kit`
   * - Inspect live GoTTY metrics and admin sessions
     - :doc:`components/system-terminal`
   * - Run in Docker, verify packages, or review evidence
     - :doc:`docker-compose`, :doc:`components/blackcart`, :doc:`components/github-infra`, :doc:`components/review`
   * - Recover a workspace or verify Windows handoff
     - :doc:`components/storage`, :doc:`components/verification`, :doc:`faq`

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
   :caption: Unified BlackDagger (3.0)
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
   :caption: Legacy Classic server and scheduler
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
