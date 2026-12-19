Blackcart and package inventory
===============================

Blackcart supplies local package metadata and an optional minimal container
distribution. The portable UI runs without it. Open **Inventory**, then choose
a package to see its platform, source, version and reason.

.. list-table::
   :header-rows: 1

   * - State
     - Meaning
     - Next step
   * - Verified
     - A nonempty local file matches its declared SHA-256.
     - Confirm that you trust the manifest's origin.
   * - Missing
     - The optional file is absent.
     - Continue using management or provision it separately.
   * - Incompatible
     - The declared platform differs from the running platform.
     - Check both the OS and architecture.
   * - Unknown
     - Metadata, readability or integrity could not be established.
     - Review the local file and its trusted digest.

The schema 1 ``inventory.json`` contains a ``components`` array. An entry uses
``name``, ``version``, ``platform``, ``source``, ``file`` and ``sha256``.
Use ``local`` as the source, a workspace-relative file and a platform such as
``linux/arm64``. The UI only inspects local files. Opening a row never installs
or launches software.

For example, the following manifest illustrates a Linux ARM64 package
entry. The sample digest stands for one byte containing ASCII ``a``.
Use the digest of the actual reviewed file for any real inventory.

.. code-block:: json

   {
     "schema": 1,
     "components": [{
       "name": "sample",
       "version": "1.0",
       "platform": "linux/arm64",
       "source": "local",
       "file": "sample.package",
       "sha256": "ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb"
     }]
   }

A missing or empty catalog produces a fallback Blackcart entry.
A different platform can produce **Incompatible** before file lookup.
For a matching platform, an empty file or digest mismatch is **Unknown**.
A verified digest checks the bytes against the local manifest. Establish
trust in that manifest separately.

See :doc:`../docker-compose` for the container layout. The Blackcart repository's
``make`` target checks local defaults. See :doc:`blackdagger-yamls` for three
inventory-related examples.

The optional :doc:`system-terminal` override enables live, read-only
GoTTY output for authenticated maintainers inside management. It adds
no container service or exposed port.
