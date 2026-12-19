Which build am I using?
=======================

Start with the program name, platform and file digest. Different local
builds can print the same version. The Classic dashboard in this checkout
shows **Server edition 2.0.0**. Portable management reports **2.6.1-local**.
It uses workspace schema 2, API v2 and Blackcart inventory schema 1.
The optional Web Kit package is **2.4.2**. For installation and supported
commands see :doc:`../platforms` and :doc:`commands`.

Identify the illustrated build
------------------------------

The following SHA-256 prefixes identify the Pass 2 candidate set. Use the full
digests in ``artifacts/pass2/release-manifest.json`` and
``artifacts/pass2/TEST-REPORT.md`` for verification. A prefix is only a lookup
aid.

.. list-table::
   :header-rows: 1
   :widths: 28 24 48

   * - Component
     - SHA-256 prefix
     - Observed coverage
   * - macOS ARM64 management
     - ``2ae2b5c33833``
     - Go ``-race`` tests (8 packages), smoke/contracts/startup/examples, real Codex & Claude Code MCP (stdio 4, HTTP 12, scoped HTTP 17).
   * - macOS ARM64 Classic
     - ``bd42e0c398ac``
     - Dedicated admin System Terminal + JSONL audit unit tests, static parse of all 64 historical workflows.
   * - Linux ARM64 management
     - ``6eb5223be870``
     - Docker offline suite (`QA-89713248`: 21 workflows / 127 assertions + 33 integration checks), 23 Pass 2 ecosystem checks, 26 operations checks, 12 System Terminal checks, 34 navigation checks, 4 container layouts and both Compose overlays.
   * - Chromium Web Kit ZIP
     - ``86c79d27a106``
     - Packaged companion in the Linux browser suite (`npm test` + 10/10 UI checks).
   * - Windows x64 management
     - ``a89aacbe2bff``
     - Unsigned cross-build (`COMPILED_ONLY`). PE32+, checksum, CycloneDX SBOM and 27 embedded assets parity verified. Native runtime & owner UAT open.

The Linux browser suite recorded 127 assertions across FLOW-01 through
FLOW-21 (all 5 stages `EVIDENCE_STRUCTURE_OK` after visual review), a 33-check
integrated workspace trace, 23 Pass 2 ecosystem assertions, 26 operations
assertions, 12 Linux System Terminal assertions and 34 navigation assertions.
The test identity includes the browser fixture and extension. Check the
per-image platform before using a screenshot. A narrow desktop view shows the
responsive layout. Windows, Safari and mobile OS results need their own runs.

Windows handoff
---------------

Use ``artifacts/pass2/windows-amd64/`` for the Pass 2 candidate. Older
directories (`artifacts/gotty/windows-amd64/`) contain earlier builds. The full
expected SHA-256 of ``blackdagger.exe`` is

.. code-block:: text

   a89aacbe2bffeae57aa2cabbe7dc85d9d71481e9bcaab23f81c4e209cb287577

Keep the matching owner sheet (`windows-owner.csv`) with this binary. Thirteen
native checks remain blocked (`BLOCKED_NO_WINDOWS_RUNNER`), including W02, W05
and W06. All eleven manual cases remain `PENDING_OWNER` with the owner.
Cross-compilation leaves runtime permissions, browser launch, stream lifecycle
and restore on Windows unverified. Follow :doc:`verification` before making a
release decision. Promotion remains off.

What the evidence covers
------------------------

In the shared workspace, open ``artifacts/map/index.html`` to follow the
integration, ``artifacts/pass2/gallery/index.html`` (and the baseline
``artifacts/readme/index.html``) to inspect reviewed captures and
``artifacts/guide/index.html`` for the earlier rendered HTML manual (note:
Sphinx HTML regeneration requires ``sphinx-build``, which is not installed in
this offline environment; read the updated ``.rst`` sources under
``blackdagger/docs/source/`` for the authoritative Pass 2 text).

* Use ``artifacts/pass2/TEST-REPORT.md`` for the Pass 2 verification summary
  and ``artifacts/gotty/TEST-REPORT.md`` / ``artifacts/TEST-REPORT.md`` for
  historical baseline records.
* Real Codex CLI and Claude Code CLI verification ran against the Pass 2 host
  binary across stdio (4 tools), HTTP review (12 tools) and scoped HTTP (17
  tools with ``evidence,inventory,docs``). Codex invoked all summary tools plus
  ``compare_reports``, ``get_tool_inventory``, ``list_wiki_pages``,
  ``get_wiki_page`` and ``validate_workflow`` with zero external model calls.
  Claude Code verified live discovery of all 4 / 12 / 17 tools.
* ``compare_reports`` and ``get_tool_inventory`` are opt-in MCP tools enabled
  via ``-mcp-scopes evidence,inventory``. See :doc:`mcp` for all scopes.

Feature boundaries
------------------

The Classic :doc:`../executors` guide and the portable
:doc:`blackdagger-yamls` catalog describe the implemented interfaces.
The former roadmap also proposed dedicated Kubernetes, Lambda, machine
learning, data pipeline, browser, Jupyter and IoT executors. These remain
outside the documented built-in catalogs. Web Kit's bundled demonstration
has its own approval flow. It cannot run as a general browser executor.

Classic supports imports and optional log forwarding. Portable management
has local definition imports, a project workspace and a deterministic
Assistant. Central fleet management, unrestricted host OS command execution, a
model-backed document generator, native DOCX or PDF export and broader
playbook collections remain outside this release. See
:doc:`workflow-collections` for the 15 shipped offline examples and the static
compatibility audit of the 64 archived legacy YAML files.
