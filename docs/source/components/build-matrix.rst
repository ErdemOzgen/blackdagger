Which build am I using?
=======================

Start with the program name, platform, and file digest. Different local
builds can print the same version string. **Unified BlackDagger** reports
**3.0.0-local** (using workspace schema 2, API v2, and Blackcart inventory
schema 1). The optional legacy Classic server reports **Server edition 2.0.0**,
and the optional **Web Kit** companion package is **2.4.2**. For installation
and supported commands see :doc:`../platforms` and :doc:`commands`.

Identify the verified v3 build
------------------------------

The following SHA-256 prefixes identify the unified **3.0.0-local** candidate
set. Use the full digests in ``artifacts/v3/release-manifest.json`` and
``artifacts/v3/TEST-REPORT.md`` for verification. A prefix is only a lookup
aid.

.. list-table::
   :header-rows: 1
   :widths: 28 24 48

   * - Component
     - SHA-256 prefix
     - Observed coverage
   * - macOS ARM64 unified binary (``bin/blackdagger`` == ``bin/management``)
     - ``6f3710bdf708``
     - Go ``-race`` + ``goleak`` tests & ``go vet`` (all 8 packages including live Unix PTY WebSocket shell & all 30 templates), ``smoke.py``, ``contracts.py``, ``test_examples.py``, real Codex & Claude Code MCP (stdio 4, scoped HTTP 17), zero forbidden deps.
   * - Linux ARM64 unified binary (``blackdagger-linux``)
     - ``9c27227d29d2``
     - Docker offline suite (`QA-81789204`: 21 workflows / 127 assertions + 33 integration checks), ``start_all_test.cjs`` (9/9 including live interactive Host Shell + remote Terminate + Config UI), 23 ecosystem checks (30 templates), 26 operations checks, 12 System Terminal checks, 34 navigation checks, 4 container layouts, and both Compose overlays.
   * - Chromium Web Kit ZIP
     - ``86c79d27a106``
     - Packaged companion in the Linux browser suite (`npm test` 11/11 + 10/10 UI checks), byte-for-byte parity verified.
   * - Windows 11 x64 unified EXE (``blackdagger.exe``)
     - ``a40c9a6cdae8``
     - Unsigned cross-build (`COMPILED_ONLY`, `UNSIGNED_TEST_ONLY`) with native ConPTY backend & 30 embedded templates. PE32+, SHA-256, CycloneDX SBOM, and 28 embedded assets parity verified. Native runtime & 11 owner manual checks remain open.
   * - macOS ARM64 Classic (legacy opt-in)
     - ``bd42e0c398ac``
     - Dedicated admin System Terminal + JSONL audit unit tests, static parse of all 64 historical workflows.

The Linux browser suite recorded 127 assertions across FLOW-01 through
FLOW-21, a 33-check integrated workspace trace, 8 zero-config ``start-all``
assertions (with 4 visually inspected screenshots), 23 ecosystem assertions,
26 operations assertions, 12 Linux System Terminal assertions, and 34
navigation assertions. Check the per-image platform before using a screenshot.
Windows, Safari, Firefox, and mobile OS results require their own runs.

Windows handoff
---------------

Use ``artifacts/v3/windows-amd64/`` for the unified ``3.0.0-local`` Windows
candidate. Earlier directories (``artifacts/pass2/windows-amd64/``,
``artifacts/gotty/windows-amd64/``) contain prior builds. The full expected
SHA-256 of ``blackdagger.exe`` is

.. code-block:: text

   a40c9a6cdae8f36d61b6307687634a33cf9583e6e7515fcd92dc8a527827b821

Keep the matching owner sheet (``windows-owner.csv``) with this binary.
Thirteen native checks remain blocked (``BLOCKED_NO_WINDOWS_RUNNER``),
including W02, W05, and W06. All eleven manual cases remain ``PENDING_OWNER``
with the owner. Cross-compilation does not establish native Windows runtime
behavior. Follow :doc:`verification` before making a release decision.

What the evidence covers
------------------------

In the shared workspace, open ``artifacts/map/index.html`` to follow the
interactive architecture map, ``artifacts/v3/gallery/index.html`` to inspect
visually reviewed ``3.0.0-local`` captures, and ``artifacts/v3/TEST-REPORT.md``
for the complete verification ledger. Earlier Pass 2 and baseline evidence
remains preserved under ``artifacts/pass2/``, ``artifacts/readme/``, and
``artifacts/guide/`` (Sphinx HTML regeneration requires ``sphinx-build``, which
is absent in this offline environment; read the ``.rst`` sources under
``blackdagger/docs/source/`` for the authoritative ``3.0.0-local`` text).

* Real Codex CLI (``0.163.0``) and Claude Code CLI (``2.1.323``) verified
  against the unified ``3.0.0-local`` binary across stdio (4 tools) and scoped
  HTTP (17 tools with ``evidence,inventory,docs`` + review), invoking read
  tools live with zero external model calls.
* ``compare_reports``, ``get_tool_inventory``, ``list_wiki_pages``,
  ``get_wiki_page``, and ``validate_workflow`` are automatically enabled by
  ``blackdagger start-all`` and opt-in via ``-mcp-scopes evidence,inventory,docs``
  in manual mode.

Feature boundaries
------------------

The unified :doc:`blackdagger-yamls` catalog and legacy Classic
:doc:`../executors` guide describe the implemented interfaces. Proposed
external Kubernetes, Lambda, machine learning, data pipeline, general browser,
Jupyter, and IoT executors remain outside the built-in offline catalog.
Central fleet management, a
model-backed document generator, and native DOCX or PDF export remain outside
this release. Interactive Host Shell is strictly scoped to authenticated local
administrators on loopback and disabled in scratch containers. See :doc:`workflow-collections` for the 30 shipped offline
examples and the static compatibility audit of all 64 archived legacy YAML
files under ``legacy-archive/``.
