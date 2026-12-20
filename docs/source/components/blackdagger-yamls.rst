Portable workflow library
=========================

The standalone library contains **30 reviewed offline examples** across three
collections (10 per collection: nine cross-edition ``executor: jq`` examples
using literal integer arrays and twenty-one multi-action portable examples
exercising state, artifacts, templates, typed wrapper actions, quality gates,
SBOM/rollback checks, and human approvals). Every example runs offline and
requires no shell, external command, remote service, or separate jq
installation.

.. list-table::
   :header-rows: 1
   :widths: 18 50 32

   * - Collection
     - Templates (10 per collection)
     - What you can check
   * - Default
     - Daily volume, Response times, Unique visits, Config validation, Change approval, Conditional routing, Step state handoff, Scoped artifact write, JSON pipeline transform, Multi-stage pipeline
     - Counts/ranges, branching state, artifact I/O, JSON transforms, wrappers, and human approval gates
   * - Cart
     - Inventory totals, Package sizes, Artifact versions, Release manifest report, State migration check, SBOM component check, Package signature gate, Config drift audit, Remediation plan triage, Bundle rollback drill
     - Package sizes/versions, SBOM & signature gates, state diffs, remediation triage, and rollback drills
   * - DevSecOps
     - Build durations, Coverage range, Review backlog, Evidence triage gate, Artifact audit report, Go quality playbook, Java quality playbook, JS quality playbook, Python quality playbook, SCA & SAST gate report
     - Build/coverage metrics, offline Go/Java/JS/Python quality playbooks, SCA/SAST triage, and artifact audits

Check the :doc:`workflow-collections` table for each file and its expected results.

The portable executor accepts five literal expressions on ``.items``. They are
``length``, ``add``, ``min``, ``max`` and ``unique | length`` after the pipe.
Empty ranges and integer overflow return validation errors. The classic
:doc:`../yaml_format` covers a broader set of executors.

Structured steps
----------------

**New review workflow** is a separate example bundled with the portable
editor. It uses ``action`` and ``with``. The following smaller workflow defines
a reusable local message, pauses for a decision and saves an artifact.

.. code-block:: yaml

   name: review
   actions:
     report.message:
       input_schema:
         type: object
         additionalProperties: false
         required: [text]
         properties:
           text: {type: string}
       template:
         action: log.write
         with: {message: 'Report {{ .input.text }}'}
   steps:
     - name: check
       action: report.message
       with: {text: checked}
     - name: approve
       depends: [check]
       action: human.task
       with: {message: Approve the reviewed report}
     - name: save
       depends: [approve]
       action: artifact.write
       with: {key: summary, value: 'Reviewed'}

A custom action expands once to a built-in. Its schema accepts string, integer,
number and boolean inputs. Keep each built-in argument a single-line string
up to 4096 bytes. Quote JSON and numeric strings in YAML. Unrecognized actions,
unknown input keys, mismatched types and mixed action and command fields fail
validation. Shell scripts and network connectors are outside this executor.

.. list-table::
   :header-rows: 1
   :widths: 42 58

   * - Action
     - Inputs and result
   * - ``noop``
     - No inputs. Emits ``ok``.
   * - ``log.write``, ``human.task``
     - ``message``. The latter waits for a decision in the browser.
   * - ``outputs.write``
     - ``value``. Emits one result line.
   * - ``artifact.write``, ``state.set``
     - ``key`` and ``value``. Store a string for this attempt or workflow.
   * - ``artifact.read``, ``state.get``, ``state.delete``
     - ``key``. Read a value or remove a workflow key.
   * - ``artifact.list``, ``state.list``, ``state.diff``
     - No inputs. List keys or compare staged keys to the previous state.
   * - ``data.convert``, ``data.pick``
     - ``json`` holds an object. Compact it or supply ``key`` to extract one field.
   * - ``jq.filter``
     - ``json`` and ``expression``. Use one of the five calculations above.
   * - ``template.render``
     - ``text`` and ``json``. Fill ``{{ .input.key }}`` from the object.

Workflow state commits on success. A pending attempt keeps its staged values
through a restart. A failed, rejected or stopped attempt leaves the previous
state intact. Each store accepts up to 100 keys. Use small synthetic values.
Artifacts are per attempt. A later attempt needs its own writer before
``artifact.read`` can find a value. A missing key produces ``NOT_FOUND``.

Validation and imports
----------------------

Use one YAML document per file. Workflow and step names begin with an
ASCII letter or digit and may contain letters, digits, underscores and
hyphens, up to 63 characters. The expanded workflow must contain 1 to 100
uniquely named steps. Dependencies are resolved before execution. A
definition can mix structured actions and the original portable ``executor: jq`` steps, each on a separate step.

Run ``bin/management validate FILE`` from the repository root.
Files are limited to 1 MiB each. For CLI validation, imports stay inside
the input file's directory. The editor resolves imports under
``definitions/`` in the active workspace. Nested paths are relative to the
importing file. Use explicit filenames. Repeated imports and absolute paths
are rejected. Validation tracks up to 32 files including a CLI root file.
A file that validates in a checkout can still fail if a dependency is absent
in the editor workspace.

.. list-table::
   :header-rows: 1

   * - Code
     - What to check
   * - ``YAML``, ``FIELD``
     - Syntax, unexpected fields, valid identifiers, step count and duplicate names
   * - ``SCHEMA``, ``ACTION``
     - Wrapper schema, built-in name, typed arguments and required fields
   * - ``IMPORT``, ``ROOT``, ``SIZE``
     - Relative paths, directory access, repeated files and file sizes
   * - ``MISSING``, ``CYCLE``
     - Dependency names and loops
   * - ``UNSUPPORTED_EXECUTOR``
     - Check whether the file belongs to the classic scheduler

To stage an independently reviewed, self-contained file, the classic
``import-template FILE EXPECTED_SHA256 WORKSPACE`` command validates its
digest and portable syntax before placing a copy in ``definitions/``.
The destination filename is the digest followed by ``.yaml``. Existing copies
are preserved. Staging alone neither adds a library entry nor starts a run.

Update a collection
-------------------

From the common workspace, edit one reviewed file and its entry in
``flow/blackdagger-default/portable/index.json``,
``flow/blackdagger-cart/portable/index.json`` or
``flow/blackdagger-devsecops/portable/index.json``.
Check its SHA-256 against the reviewed bytes before syncing. Files outside
these lists stay outside the portable package.

.. code-block:: console

   $ python3 -B blackdagger/acceptance/library.py --sync
   $ make -C blackdagger test-library
   $ make -C blackdagger management

The tests create distinct copies and evaluate each example locally. The UI also
submits the template digest when making a copy. Refresh the library if the digest
has changed. Existing copies retain their own revisions.
