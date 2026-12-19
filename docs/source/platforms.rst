Platforms and editions
======================

This guide describes portable management |release| and the classic server in
the same checkout. Check the program name before using an example. The Windows
file named ``blackdagger.exe`` contains the **management** program. It accepts
management flags and subcommands.

.. list-table::
   :header-rows: 1
   :widths: 24 40 36

   * - Platform
     - What runs there
     - Verification for this candidate
   * - Windows 11 x64
     - Standalone management EXE with embedded UI, local library and review example.
       A local browser is required.
     - Cross-compiled. PE format, checksum and embedded files checked. Native
       tests, rollback and owner acceptance remain open.
   * - macOS
     - Native management binary or the classic CLI, server and scheduler.
     - ARM64 host tests and Chromium checks ran for both interfaces.
       Intel Mac runtime coverage is unverified.
   * - Linux
     - Management binary, classic CLI and scheduler, or a Linux management
       container.
     - ARM64 management and Chromium ran in isolated Docker. This covers
       neither a native desktop nor every classic executor.
   * - Docker on a Linux engine
     - BlackDagger and Blackcart package the same management application.
       Choose the architecture of the engine, including on Docker Desktop.
     - ARM64 container checks cover both build contexts and persistent
       volumes. An AMD64 build option exists. These checks do not certify AMD64.
   * - Browser
     - A browser on the same machine opens the local URL. Web Kit is an
       optional Chromium Manifest V3 extension.
     - Chromium desktop and narrow viewport tests. A small viewport does
       not establish mobile OS, Firefox or Safari compatibility.

The classic release configuration lists Linux and macOS with AMD64, ARM64
and ARMv7 architecture settings. A listed target still needs a compatible
Go build and a runtime test for that OS and CPU combination. The portable
Windows build has its own entry point. There is no Windows classic scheduler
or native Windows container in this delivery. See :doc:`components/verification`
for the exact checks still required.

Which edition has the feature?
------------------------------

.. list-table::
   :header-rows: 1
   :widths: 23 39 38

   * - Task
     - Portable
     - Classic
   * - Browse
     - Dashboard, latest observations, history, filters, workflow ID lookup
     - Dashboard, today's timeline, DAG files, tag and text search, node selector
   * - Define work
     - 15 offline templates, five-step review example, 16 local actions, typed wrappers, version history and interactive graph
     - :doc:`yaml_format`, parameters, imports, callbacks and :doc:`executors`
   * - Run
     - Manual start, human decisions with notes, retry lineage, 101+ paginated history and per-step timings
     - CLI or server actions, :doc:`scheduler`, dependencies and sub-workflows
   * - Inspect
     - Recorded YAML, masked-first cross-page search, artifacts, folder Wiki, Terminal, Diagnostics and Admin System Terminal
     - Spec, step and scheduler logs, status, history and optional admin-gated System Terminal
   * - Integrate
     - Scoped v2 API, stdio/HTTP MCP (up to 17 scoped tools), Web Kit, local inventory, reports and Assistant
     - v1 API, configured remote nodes, log forwarding and email
   * - Persist
     - One schema 2 workspace per data directory
     - DAG files, history, suspension flags, logs and configuration

Both editions can show :doc:`components/system-terminal` with authenticated
access. Classic shows the local process. Portable management adds project
counts and provides a separate workflow console. See :doc:`components/build-matrix`
for the version and test record of each edition.

Both dashboards use the same dark theme and English controls. The app keeps
user-written text intact. The optional :doc:`components/web-kit` recorder
recognizes two approved input phrases, including a Turkish phrase. Input
language does not switch the interface.

Using both editions
-------------------

Use different ports and data directories. For example, reserve port 8080
for the classic server and start management with ``-port 0``. Open the
printed numeric loopback URL. A classic DAG will not appear automatically
in the portable library. Use :doc:`components/storage` to copy selected
history and compatible definitions.
