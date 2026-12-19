How BlackDagger fits together
=============================

The local workspace owns workflow definitions, revisions, attempts, Wiki
pages and review decisions. The browser and its companions use those same
identifiers. The classic installation manages a different set of DAG files
and processes. A one-time snapshot import is available in :doc:`components/storage`.

Follow one result
-----------------

#. Copy a library template. The portable editor assigns a workflow ID.
   Saving changes increments its revision, even if the display name changes.
#. Start that revision. Its run ID identifies the result. A retry has a new
   run ID, a higher attempt number and a link to the previous run.
#. Compare the run in **History**, the Web Kit popup, the CLI summary and
   MCP. Match the project, workflow and run IDs before comparing status.
   Reload after a restart. The history remains and browser grants expire.
#. To review findings, import a separate pair of local reports. A run
   finishing successfully does not create an evidence report automatically.

What each repository supplies
-----------------------------

* **BlackDagger** contains both applications. See :doc:`platforms` to choose
  one. The :doc:`components/api` describes portable observations and :doc:`rest`
  describes the classic HTTP interface.
* **Default, Cart and DevSecOps** provide the three reviewed collections in
  :doc:`components/blackdagger-yamls`. A build embeds a verified copy.
* **Blackcart** provides :doc:`components/blackcart` and an optional Linux
  container build context. It can be absent while management is running.
* **Web Kit** provides :doc:`components/web-kit`. Pairing grants read access.
  Recording and replay require a separate user action in the demo tab.
* **GitHub Infra** provides historical metadata and offline governance checks.
  :doc:`components/github-infra` explains how Sources interprets that data.

The built-in :doc:`components/review` uses local rules and a shared budget.
External clients such as Codex and Claude Code use :doc:`components/mcp`.
The default stdio profile reads summaries. An optional HTTP profile lets a
client propose specific changes and run actions for a maintainer to review.
