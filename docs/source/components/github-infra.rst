GitHub Infra and historical results
===================================

The infrastructure checkout inventories 30 retired workflows in ``archive/jobs`` and
``github-yamls``. The local governance check inventories both trees and checks
for unexpected active workflows. Keep archived files outside the active workflow
directory. Review any change to the catalog before accepting new digests.

Run the offline check from the common workspace.

.. code-block:: console

   $ cd blackdagger-github-infra
   $ python3 -B -m unittest -v

**Sources** in :doc:`management` reads existing local metadata.
An expired artifact stays expired. An unavailable source stays unknown.
API readiness and delivery health are separate. A degraded delivery signal may
appear while the local API remains ready.

For a comparison, use a sanitized local report in :doc:`review`. No account,
personal access token, repository connection or remote job is needed.

Read the Sources panel
----------------------

A trusted local exporter can place a small ``sources.json`` file in the
workspace. This example represents a pre-existing, expired artifact and two
dropped delivery records.

.. code-block:: json

   {
     "selected": "demo",
     "runs": [{"repo": "demo", "expired": true}],
     "dropped": 2
   }

Expect ``artifact`` to be ``expired`` and ``delivery`` to be ``degraded``
while ``apiReady`` remains true. Without readable metadata both external
states are unknown. A zero drop count is not an end-to-end delivery receipt.

The optional ``before`` and ``after`` objects can contain a component or
package list. The panel counts removed names and entries with an unknown
license. ``previousAPI`` and ``api`` supply the change in operation count
from path methods or request items. These are metadata summaries. Package
verification is a separate :doc:`blackcart` check.

A classic log forwarder can update the aggregate drop count using
``logForwarding.sourcesDirectory``. Leave this option unset unless the
forwarder is the only writer to a trusted local metadata directory. It
preserves the other fields. A restart resets the forwarder's counter.
