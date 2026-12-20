Local Docker Compose
====================

The supported Compose profile starts the management application. It publishes
the UI at ``127.0.0.1:8080`` and stores the workspace in a named volume mounted
at ``/data``. The container runs as UID and GID 65532, drops all capabilities
and uses a read-only root filesystem.

Prepare the local Linux binary using :doc:`docker`. Provision a private
``access.local`` file in the selected checkout with an independently generated
high-entropy access secret of at least 32 characters. Keep it outside images,
source control and screenshots. Compose mounts the file at runtime. Check that
the container user can read it before starting.

.. code-block:: console

   $ docker compose config --quiet
   $ docker compose build
   $ docker compose up --pull never

Use the loopback address and provide the local access secret at the Basic
authentication prompt. Keep this single-user instance private. There is no
shared terminal, SSH service, Docker socket or remote package pull in the default
profile. The browser companion is optional and installed separately.

Stop the project with ``docker compose down``. Preserve the named volume.
Use a separate test volume when verifying :doc:`components/verification`.
The :doc:`components/blackcart` checkout uses the same management layout.
For embedded GoTTY output, see the optional override in
:doc:`components/system-terminal`.
