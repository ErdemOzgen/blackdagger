Installation and first launch
=============================

Choose an edition in :doc:`platforms`. Run the application as a regular user
and use a private, writable workspace. All example commands use synthetic
data. A packaged management binary already includes its web assets, fonts,
workflow templates and local action engine. Go, Node, Docker, Blackcart,
Web Kit and a model account are optional at runtime.

Windows 11 x64 test build
-------------------------

Start in the delivered ``windows-amd64`` folder in PowerShell. Before launching,
compare the full SHA-256 with the separately trusted handoff and the sidecar.

.. code-block:: powershell

   Get-FileHash .\blackdagger.exe -Algorithm SHA256
   Get-Content .\blackdagger.exe.sha256

This is an unsigned test candidate. If the digest differs or system policy
blocks execution, stop. The owner performs the manual checks with the worksheet
for this digest. See :doc:`components/verification`.

.. code-block:: powershell

   .\blackdagger.exe version
   .\blackdagger.exe -data ".\Demo Workspace" -port 0 -base /local/

Windows attempts to open the default browser. If no tab opens, use the exact
address printed in the console. Keep the console open while working. Use
Ctrl+C to stop the server. Reuse the same directory on the next launch.

Linux and macOS
---------------

From the repository root, build management for the host with the pinned Go
toolchain and cached modules. Skip the build step when using a prepared binary.

.. code-block:: console

   $ make management
   $ bin/management version
   $ bin/management -data "Demo Workspace" -port 0 -base /local/

Open the printed URL manually on Linux and macOS. The current Unix implementation
does not launch a graphical browser. The service listens on IPv4 loopback.
With no port flag it uses 8080. With ``-port 0`` the OS chooses a free port,
which can change on restart. The URL prefix must begin and end with a slash.

A new workspace contains project **Alpha** and workflow **demo**. Continue to
:doc:`quickstart`. See :doc:`components/commands` for access flags, exit
codes and automation.

Developer builds
----------------

Run these targets from the BlackDagger checkout with Go 1.27.5, cached
dependencies and Python 3.9 or later. Building the documentation itself
requires Python 3.12 or later.

.. list-table::
   :header-rows: 1

   * - Target
     - Output
   * - ``make management``
     - ``bin/management`` for this host
   * - ``GOARCH=arm64 make linux-management``
     - ``blackdagger-linux`` for Linux ARM64. Use ``amd64`` for an x64 engine.
   * - ``make windows-management``
     - The Windows candidate and worksheet in the common workspace under
       ``artifacts/windows-amd64``. Requires the sibling plan and a fresh destination.
   * - ``make build``
     - Classic UI and ``bin/blackdagger``. Requires Node, Yarn and frontend
       dependencies in addition to the Go build environment.

For a Linux container continue with :doc:`docker` and :doc:`docker-compose`.
For an existing classic deployment, start only the web server with
``bin/blackdagger server``. Read :doc:`config` and :doc:`cli` before
running any scheduler.
