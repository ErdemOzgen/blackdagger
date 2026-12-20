Prepare a Linux management image
================================

Select the architecture of the local Docker engine. For an ARM64 engine,
run the following commands in the BlackDagger checkout.

.. code-block:: console

   $ GOARCH=arm64 make linux-management
   $ docker build --network=none --pull=false -t local/blackdagger:management .

Use ``GOARCH=amd64`` on an AMD64 engine. The scratch image contains the
reviewed binary and inventory metadata. The runtime workspace belongs in a
separate volume. Follow :doc:`docker-compose` to mount a private access secret
and restrict the published port.

For a Blackcart build, copy the same reviewed ``blackdagger-linux`` file into
the Blackcart build context. Verify the SHA-256 on both copies before building.
Keep unrelated data and historical packages out of the context.

The separate acceptance runner uses a digest-pinned local image and no external
network. See ``acceptance/README.md`` in the checkout for input and cleanup
requirements.
