.. _Remote Instance Configuration:

Classic node selection
======================

The classic dashboard can show a node selector. The default node is
``local``. A configured node directs supported DAG requests through the
classic server. Use a distinct name for each authorized installation.
Changing the selected node changes the destination of supported writes
as well as reads. Check the top bar before each operation.

In the classic :doc:`config`, each ``remoteNodes`` entry has a ``name`` and
an ``apiBaseUrl`` ending in the target v1 API prefix. For a second private
loopback instance on the same host, a minimal example is shown below.

.. code-block:: yaml

   remoteNodes:
     - name: local-review
       apiBaseUrl: "http://127.0.0.1:8081/api/v1"
       skipTLSVerify: false

Configure the node's credentials separately if required. The server uses
Basic authentication when ``isBasicAuth`` is enabled and otherwise checks
``isAuthToken`` for bearer authentication. Do not set both for a node.
Keep certificate verification enabled and protect any stored credentials.

An unreachable node may leave a view incomplete. Confirm connectivity and
the selected node before retrying. Node selection does not pair Web Kit,
connect MCP or merge the node's history into portable management. Use
:doc:`components/storage` for a deliberate snapshot import.
