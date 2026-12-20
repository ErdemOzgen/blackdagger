Verification and recovery
=========================

See :doc:`build-matrix` for the tested file digests, platform limits and pending checks.

Local checks
------------

From the common workspace, use the pinned toolchain and cached dependencies.
The browser checks require Playwright with its matching Chromium build.
The classic check requires a fresh production UI bundle.

.. code-block:: console

   $ make -C blackdagger test-library
   $ make -C blackdagger test-management
   $ make -C blackdagger test-navigation
   $ make -C blackdagger test-workspace
   $ make -C blackdagger test-mcp-clients
   $ make -C blackdagger test-operations
   $ npm --prefix blackdagger-web-kit test
   $ npm --prefix blackdagger-web-kit run build

The workspace check opens both local applications with the nine cross-edition
templates (Portable additionally embeds six multi-action templates, 15 total).
It verifies the original BlackDagger artwork against the README file, checks
that the bundled Inter font loads and compares positions, computed styles and the rendered pixels of equivalent
controls at widths of 1400, 860 and 390 CSS pixels. It also checks keyboard
navigation, retained input and the selected workflow in both applications.
With a Turkish browser locale both editions must keep their English labels
and omit the language switch. The navigation check repeats keyboard and
zoom tests in English and Turkish browser locales. Open the comparison report in the private evidence package
to inspect the full screens and the different actions each edition offers.

The unified zero-config check (`blackdagger/acceptance/start_all_test.cjs`)
runs in isolated offline Docker Chromium and verifies ``blackdagger start-all``
with zero manual keys or environment variables: auto-provisioned
``blackdagger.yaml``, mode-``0600`` ``secrets/{operator,admin,mcp}.key``,
``clients/*`` snippets, unauthenticated ``401`` refusal, 17-tool scoped HTTP
MCP with admin-route rejection, single-use 2-minute bootstrap unlock into
``Alpha / Admin``, one-time token reuse rejection, auto-enabled System Terminal
Administration, atomic config persistence from **Connections → Workspace
configuration**, and zero horizontal overflow at 390 CSS pixels.

The Pass 2 / v3 ecosystem check (`blackdagger/acceptance/ecosystem_features.cjs`) runs
in isolated offline Docker Chromium and exercises dedicated admin role
separation, active session listing and remote revocation, direct jump to masked
output, 105-attempt history pagination, bidirectional retry lineage,
masked-first cross-page log search (verifying zero secret oracle), 15 library
templates, editor version history, human approval decision notes with SSE
preservation, graph zoom, folder-organized Project Wiki, scoped 17-tool HTTP
MCP and protocol ``2024-11-05`` interoperability, and 390px mobile layout.

The operations check exercises the authenticated HTTP endpoint, human review,
step selection, visible graph edges, timing, Wiki revisions, terminal commands,
failed attempts and a narrow layout. It uses synthetic data. Use a fresh
destination for each capture set. Review the separate results screenshot
and the actual application views before accepting them.

Checking the guide
------------------

From the BlackDagger checkout, use the Python environment described in
:doc:`../contrib`. Run ``make -C docs check`` to validate the English
manual and its catalogs. With the matching host binary in ``bin/``, run
``make -C docs check-examples`` for the portable examples. These checks use
temporary directories and numeric loopback. The browser check in
``docs/check_browser.cjs`` loads the generated HTML from disk.

Product evidence
----------------

The private browser suite runs a fresh workspace for every flow. It checks
persisted results as well as the visible control and outcome. Each stage contains
a separate results image and a manifest of image digests. A reviewer must check
privacy and compare each image to the assertions before accepting the stage.
Use only reviewed copies when preparing a README. Keep generated evidence,
archives and binaries outside repository history.

Windows candidate
-----------------

The Windows 11 x64 target is the standalone local management application.
Its UI lives inside the executable. It does not depend on the toolchain,
Blackcart or a browser extension. The owner needs a supported local browser.

The delivery folder contains the executable, SHA-256 sidecar, build metadata,
automated results and a blank owner sheet. Match the exact delivered bytes to
the sidecar. A PE header check and a cross-build establish architecture and
identity. Native runtime checks and owner testing remain separate. Only the
owner records manual outcomes for that digest. Respect operating system policy
on unsigned binaries. Keep unsigned candidates in an isolated test environment.

The delivery has three outstanding platform checks.

* **W02** covers native file paths, permissions, locking and process behavior.
* **W05** requires automated testing on a clean Windows standard-user profile.
* **W06** requires rollback to a trusted prior Windows candidate.

The 11 cases in ``windows-owner.csv`` belong to the owner. Match the EXE
digest in every row before recording any results. The owner checks offline
launch, workflow behavior, browser fallback, locking and recovery. A new
binary needs a new sheet. A Linux screenshot or a successful Windows
cross-build cannot complete any manual case.

Recovery
--------

Stop the new instance before changing the workspace. Restore the original
snapshot to a separate private directory, use the previously trusted binary,
then compare the workflow IDs, attempt counts and suspension flags. Keep revoked
credentials inactive. A successful Linux rollback covers that platform only.

The offline ``stage-update`` command checks a detached signature against
a separately provisioned ``trusted-update.pub``. A valid package becomes
``candidate.pending`` for human review. A failed check leaves the current
binary untouched. There is no automatic update download.

Use a separately trusted Base64-encoded Ed25519 public key and a raw detached
signature over the exact package bytes. The local package must be a nonempty
regular file of at most 128 MiB. The command returns ``STAGED_FOR_REVIEW``
on success or ``UPDATE_REJECTED`` on failure. See :doc:`commands` for the
argument order and :doc:`storage` for snapshot handling.
