Management CLI and workflow terminal
====================================

Use the **CLI** in an operating system terminal to launch the portable
application, validate files or read a workspace. Use **Terminal** in the
browser to operate on workflows. Use **Diagnostics** on an attempt to check
a short summary. Open :doc:`system-terminal` to watch read-only GoTTY
output. These panels do not launch a host shell. See :doc:`../cli` for
the classic executable.

Choose a panel
--------------

.. list-table::
   :header-rows: 1
   :widths: 25 36 39

   * - Panel
     - Who can open it
     - Typical task
   * - **Terminal**
     - Portable maintainer, sidebar
     - Use one of 17 workflow commands to select a workflow, inspect steps or start a saved revision.
   * - **Diagnostics**
     - Portable maintainer, selected attempt
     - Read health or a masked summary with six fixed controls.
   * - **System Terminal**
     - Authenticated portable maintainer or Classic local Basic user, when enabled
     - Follow read-only GoTTY process samples. Portable adds project counts.

A Blackcart container uses the portable controls. Its measurements describe
the application process inside the container. OS administration remains
separate from all three panels.

Management CLI
--------------

The command form is ``bin/management [flags] [command [arguments]]``.
On Windows use ``.\blackdagger.exe``. Place flags before the command.
With no command, management opens a workspace and serves the browser UI.

.. list-table::
   :header-rows: 1
   :widths: 37 63

   * - Command
     - Purpose
   * - ``version``
     - Print the management release string.
   * - ``validate FILE``
     - Check one portable definition and its local imports. JSON output
       includes a code, an error field when available, or the ordered steps.
   * - ``summary``
     - Read the existing Alpha workspace as schema 2 JSON. Examine
       ``partial`` before using the items. This command does not start a server.
   * - ``quality REPORT``
     - Read a local JSON or supported SARIF report and return a decision.
       See :doc:`review` for formats and exit codes.
   * - ``mcp``
     - Start the four-tool stdio process. Use :doc:`mcp` for HTTP profiles.
   * - ``import-v1 SNAPSHOT MAP``
     - Import explicitly mapped records into a fresh workspace. See :doc:`storage`.
   * - ``stage-update PACKAGE SIGNATURE``
     - Check the local signature and stage a candidate for human review.
       See :doc:`verification`.

.. code-block:: console

   $ bin/management version
   $ bin/management validate internal/management/web/review.yaml
   $ bin/management -data "Demo Workspace" summary

Server options
--------------

.. list-table::
   :header-rows: 1
   :widths: 33 67

   * - Flag
     - Effect
   * - ``-data DIR``
     - Select the workspace. Repeat this flag in each process that must
       see that workspace. A relative path uses the process working directory.
   * - ``-port NUMBER``
     - Listen on port 8080 by default. Zero requests an available port.
   * - ``-base /local/``
     - Prefix the web UI, v2 API and optional HTTP MCP endpoint. The
       default is ``/``. Each segment accepts letters, digits, hyphens and underscores.
   * - ``-no-browser``
     - Print the address and suppress automatic browser launch on Windows.
   * - ``-viewer``
     - Restrict this browser instance to project summaries. This flag
       does not change file permissions for a user with direct access.
   * - ``-access-file FILE``
     - Require a password for browser access. Use a private file containing
       a single high-entropy line of at least 32 characters.
   * - ``-mcp-key-file FILE``
     - Enable local HTTP MCP with a dedicated bearer key. The browser
       password and MCP key must differ.
   * - ``-mcp-review``
     - Enable proposals and approved changes. Requires both credential files.
   * - ``-container``
     - The bundled image uses this mode to read its mounted access secret
       and listen inside the container. Use the supplied :doc:`../docker-compose`
       profile to restrict host publication.

Use owner-only files of at most 256 bytes for the two local credentials.
Do not place their contents on a command line. The application rejects
HTTP MCP in viewer and container modes. Leave ``-container`` to the image.

For normal startup a clean shutdown returns 0. Invalid input or an unavailable
workspace usually returns 2. A locked directory returns 4 and a listener
failure returns 5. Check the printed diagnostic as well as the exit code.
The separate ``quality`` command uses its own decision codes.

Browser Terminal
----------------

Open **Terminal** as a maintainer. Select an existing workflow with ``use ID``
or create a private example with ``new``. A command in the side list fills
the input. Press Enter to submit it. Replace ``ID`` and ``RUN`` with the actual
identifiers. Brackets mean the run ID is optional.

.. list-table::
   :header-rows: 1
   :widths: 35 65

   * - Command
     - What happens
   * - ``help``, ``system``, ``actions``
     - List commands, show platform and uptime, or list the local action catalog.
   * - ``ls``, ``use ID``
     - List up to 100 workflows or select one by ID. Use Dashboard for later pages.
   * - ``new``
     - Create and select a five-step review example without starting it.
   * - ``show``, ``steps``, ``validate``
     - Inspect the saved YAML, ordered steps or validation result.
   * - ``edit``, ``wiki``
     - Open the editor or the selected workflow's runbook.
   * - ``start``, ``retry RUN``
     - Run the saved revision or retry its latest eligible failed attempt.
       Use **Inspect attempt** for operator decisions.
   * - ``history``, ``logs [RUN]``, ``timing [RUN]``
     - List recent attempts, read masked lines or inspect step durations.
       Without a run ID the latter commands select the latest attempt.
   * - ``clear``
     - Empty the displayed buffer and command history. Saved runs remain intact.

Up and Down recall up to 50 entries. Ctrl+L clears the display. The buffer
holds up to 200 lines. Leaving the view, five idle minutes or thirty total
minutes ends the console session. Command chaining and shell syntax are
unsupported. Keep secrets out of definitions and commands.

Run diagnostics
---------------

Open an attempt and choose **Diagnostics**. The fixed operations are
**Help**, **Version**, **Health**, **Status**, **Summary** and **Clear**.
Status and Summary use the selected run. Escape closes the dialog. Use
:doc:`management` for the graph, recorded source and masked output.
