Evidence and local review
=========================

Compare reports
---------------

Import a sanitized baseline and current report under **Evidence**.
The importer accepts supported local JSON and SARIF 2.1.0 data up to 900,000 bytes.
A repeated import of the same report does not add a duplicate. Select **New**,
**Continuing**, **Unresolved** or **Closed**, then open a finding to inspect
its source. Missing findings in a partial current report remain unresolved.

Check the export preview before downloading Markdown or JSON, or printing.
The preview covers the comparison even when you filter the findings list.

Review a possible closure
-------------------------

#. Match the finding ID, rule, location and scope in the two source reports.
   Check the timestamps and the coverage of the newer observation.
#. Open the linked evidence. Record what changed, who reviewed it and
   which observation confirms the resolution in a protected review record.
   A missing row alone leaves the outcome unresolved.
#. Keep the original reports and the decision together. The comparison
   has no manual close control. Recheck the exported comparison for
   unrelated rows before sharing it.

The available outputs are Markdown, JSON and browser printing. A browser
may offer a PDF printer. BlackDagger has no dedicated DOCX or PDF exporter.

Try a comparison
----------------

Save the following examples as ``baseline.json`` and ``current.json``
respectively. Import the baseline first. The most recent two distinct
reports in the project form the comparison.

.. code-block:: json

   {
     "id": "B-01",
     "partial": false,
     "items": [
       {"id": "F-01", "rule": "format", "location": "section-a"},
       {"id": "F-02", "rule": "label", "location": "section-b"}
     ]
   }

.. code-block:: json

   {
     "id": "C-01",
     "partial": true,
     "items": [
       {"id": "F-02", "rule": "label", "location": "section-b"},
       {"id": "F-03", "rule": "format", "location": "section-c"}
     ]
   }

Expect **New** F-03, **Continuing** F-02 and **Unresolved** F-01.
**Closed** remains empty. The current comparison engine does not mark
an absent finding closed, even when both reports are complete. A change
to the rule or location for an existing ID also makes the comparison
partial and leaves the earlier finding unresolved.

A report ID consists of one uppercase letter, a hyphen and 1 to 12 digits.
Each finding ID uses the same format with the letter F and must be unique
in that report. A rule or location is a short label of 1 to 64 ASCII
letters, digits or hyphens. Use up to 5,000 findings. A complete report
without findings uses ``"items": []``. Reusing an ID with different content
causes a conflict. A new report clears the previous analysis task.

The SARIF reader accepts a restricted single-run 2.1.0 representation.
It reads ``automationDetails.id`` and ``properties.partial`` on the run
and ``ruleId``, ``properties.id`` and ``properties.location`` on each
result. An empty SARIF results list cannot produce the required findings
array in this version. Use the local JSON form for an empty report.
External property files and reference fields are rejected.

Check a report offline
----------------------

Run ``bin/management quality REPORT``. This reads a file up to 1 MiB,
prints a JSON decision and returns the corresponding process exit code.
A quality check does not import the file or run a workflow.

.. list-table::
   :header-rows: 1

   * - Exit
     - Decision
     - Example
   * - 0
     - ``pass``
     - Valid complete JSON with an empty items array
   * - 1
     - ``fail``
     - Complete report with findings, such as ``baseline.json`` above
   * - 2
     - ``invalid``
     - Missing, malformed, oversized or unsupported input
   * - 3
     - ``incomplete``
     - Partial report, including ``current.json`` above

Review a draft
--------------

Open **Assistant**, choose a shared budget from 0 to 100 and select
**Analyze comparison**. The built-in analysis runs locally with deterministic
rules. Each completed role costs 20 units.

#. The summarizer reads the comparison.
#. The evidence reviewer checks the associated evidence IDs.
#. The report drafter prepares new findings for human review.

The tree shows states, costs and source IDs. Pause or resume work, limit the
scope to new findings, or cancel. With 20 units only the first role completes.
A budget pause preserves the observed state. Begin another comparison with
sufficient units to complete all three roles.

Follow each draft link back to its source. Verify the scope and the report's
completeness before sharing anything. The local workflow creates no tickets and
performs no publication. External readers have a separate :doc:`mcp` interface.
