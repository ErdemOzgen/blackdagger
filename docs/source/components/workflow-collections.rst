Workflow collections and expected results
=========================================

Open **Library**, select any of the **30 verified offline templates** (10 per
collection), choose **Use template**, validate the copy, and select **Start**.
Compare **Masked output** with the table. Each row lists the steps in
dependency order. Changing the sample inputs changes the expected values. The
separate five-step review example is described in :doc:`../quickstart`.

.. list-table::
   :header-rows: 1
   :widths: 16 32 52

   * - Collection
     - File stem
     - Expected results
   * - Default
     - ``daily-volume``
     - count 7, total 158
   * - Default
     - ``response-times``
     - count 6, minimum 73, maximum 112
   * - Default
     - ``unique-visitors``
     - count 7, distinct 5
   * - Default
     - ``config-validation``
     - Portable actions (4 steps: ``data.pick``, ``data.convert``, ``template.render``, ``artifact.write`` -> ``config_report``)
   * - Default
     - ``change-approval``
     - Portable actions (5 steps: ``jq.filter``, ``state.set``, wrapper ``audit.note``, ``human.task``, ``artifact.write`` -> ``change_ticket``)
   * - Default
     - ``conditional-routing``
     - Portable actions (5 steps: ``data.pick``, ``jq.filter``, ``state.set``, ``template.render``, ``outputs.write`` -> ``route-primary-ready``)
   * - Default
     - ``step-state-handoff``
     - Portable actions (5 steps: ``state.set``, ``state.get``, ``template.render``, ``log.write``, ``state.delete``)
   * - Default
     - ``scoped-artifact-write``
     - Portable actions (4 steps: ``artifact.write``, ``artifact.list``, ``artifact.read``, ``outputs.write`` -> ``artifact-hello-verified``)
   * - Default
     - ``json-pipeline-transform``
     - Portable actions (4 steps: ``jq.filter``, ``data.pick``, ``data.convert``, ``template.render``)
   * - Default
     - ``multi-stage-pipeline``
     - Portable actions (5 steps: ``state.set``, wrapper ``stage.log``, ``noop``, ``human.task``, ``artifact.write`` -> ``pipeline_report``)
   * - Cart
     - ``inventory-totals``
     - count 4, total 83, maximum 31
   * - Cart
     - ``package-sizes``
     - minimum 15, maximum 86, total 201
   * - Cart
     - ``artifact-versions``
     - count 7, distinct 4
   * - Cart
     - ``release-checksum-report``
     - Portable actions (5 steps: ``data.pick``, ``template.render``, ``artifact.write``, ``artifact.read``, wrapper ``manifest.log``)
   * - Cart
     - ``state-migration-check``
     - Portable actions (6 steps: ``state.set``, ``state.get``, ``state.diff``, ``state.list``, ``outputs.write`` -> ``migration-state-ok``)
   * - Cart
     - ``sbom-component-check``
     - Portable actions (4 steps: ``jq.filter``, ``data.pick``, ``template.render``, ``artifact.write`` -> ``sbom_verification``)
   * - Cart
     - ``package-signature-gate``
     - Portable actions (5 steps: ``data.convert``, ``state.set``, ``human.task``, ``artifact.write``, ``log.write``)
   * - Cart
     - ``config-drift-audit``
     - Portable actions (5 steps: ``state.set``, ``state.set``, ``state.diff``, ``state.list``, ``outputs.write`` -> ``config-drift-zero``)
   * - Cart
     - ``remediation-plan-triage``
     - Portable actions (4 steps: ``jq.filter``, ``template.render``, ``human.task``, ``artifact.write`` -> ``remediation_batch``)
   * - Cart
     - ``bundle-rollback-drill``
     - Portable actions (4 steps: ``artifact.write``, ``artifact.read``, wrapper ``rollback.note``, ``outputs.write`` -> ``rollback-drill-passed``)
   * - DevSecOps
     - ``build-durations``
     - minimum 30, maximum 58
   * - DevSecOps
     - ``test-coverage``
     - count 5, minimum 87, maximum 98
   * - DevSecOps
     - ``review-backlog``
     - count 5, total 15, maximum 7
   * - DevSecOps
     - ``evidence-triage-gate``
     - Portable actions (5 steps: ``data.pick``, ``template.render``, ``human.task``, ``artifact.write``, ``log.write``)
   * - DevSecOps
     - ``artifact-audit-report``
     - Portable actions (5 steps: ``data.convert``, ``artifact.write``, ``artifact.list``, ``artifact.read``, ``outputs.write`` -> ``audit-artifact-verified``)
   * - DevSecOps
     - ``go-quality-playbook``
     - Portable actions (5 steps: ``jq.filter``, ``data.pick``, ``template.render``, ``human.task``, ``artifact.write`` -> ``go_quality_gate``)
   * - DevSecOps
     - ``java-quality-playbook``
     - Portable actions (5 steps: ``data.convert``, ``data.pick``, ``template.render``, ``artifact.write``, ``artifact.read``)
   * - DevSecOps
     - ``js-quality-playbook``
     - Portable actions (4 steps: ``jq.filter``, ``state.set``, wrapper ``quality.note``, ``outputs.write`` -> ``js-playbook-verified``)
   * - DevSecOps
     - ``python-quality-playbook``
     - Portable actions (5 steps: ``data.pick``, ``data.convert``, ``template.render``, ``human.task``, ``artifact.write`` -> ``python_gate_decision``)
   * - DevSecOps
     - ``sca-sast-gate-report``
     - Portable actions (5 steps: ``jq.filter``, ``template.render``, ``artifact.write``, ``artifact.list``, ``log.write``)

Where the files come from
-------------------------

Each sibling repository under ``flow/`` has a ``portable/index.json``
with version 1. Each entry supplies the ID, title, description, optional
``mode`` (``jq`` or ``actions``), and SHA-256 of the corresponding
``portable/ID.yaml``. Open the README in ``blackdagger-default``,
``blackdagger-cart``, or ``blackdagger-devsecops`` for direct file links.

Static compatibility audit of 64 archived legacy workflows
----------------------------------------------------------

The 64 historical Classic YAML files across the three ``flow/`` repositories
are archived cleanly under ``legacy-archive/`` (14 in ``blackdagger-default/legacy-archive/``,
40 in ``blackdagger-cart/legacy-archive/``, and 10 in
``blackdagger-devsecops/legacy-archive/``) with zero top-level legacy files
remaining. Every file was audited via static analysis only (no execution
and no environment expansion, verified by ``TestLegacyFlowStaticCompatibility``
in ``internal/dag/legacy_compat_test.go``):

* **Classic engine static parse**: **64 / 64** parse cleanly with
  ``dag.LoadWithoutEval``.
* **Portable engine static validation**: **0 / 64** validate in Portable
  (``60`` fail ``YAML:document`` due to Classic shell/multi-doc syntax or
  unsupported keys, and ``4`` fail ``FIELD:name``).
* **Policy**: All benign default and DevSecOps workflow patterns plus defensive
  package/SBOM/remediation workflows now ship as native Portable v3 templates
  under ``portable/`` (30 total). All 64 historical Classic files remain
  untouched byte-for-byte under ``legacy-archive/``, indexed with exact SHA-256
  digests in each repository's ``ARCHIVE.md``, and excluded from automatic
  execution.

To check the library from the shared workspace, run

.. code-block:: console

   $ python3 -B blackdagger/acceptance/library.py
   LIBRARY_OK 30

This check reads metadata and compares the embedded library byte for byte.
It does not execute workflow steps. For a deliberate change, review each
portable file, its expected output, and its digest together. After review,
regenerate the library with ``python3 -B blackdagger/acceptance/library.py --sync``
and check the diff. Rebuild BlackDagger and test a new copy. Existing
workspace copies retain their own IDs, revisions, and edits. For imports
and local actions, continue to :doc:`blackdagger-yamls`.
