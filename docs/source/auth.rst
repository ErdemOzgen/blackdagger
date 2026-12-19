.. _Basic Auth:

Classic browser authentication
==============================

The classic server defaults to ``127.0.0.1:8080``. It rejects a non-loopback
bind without authentication and rejects incomplete credentials. Keep a
local instance on loopback. Browser requests with an Origin header must
match the server scheme and host, including the port.

For a private browser login, set ``BLACKDAGGER_IS_BASICAUTH=1`` and supply
both ``BLACKDAGGER_BASICAUTH_USERNAME`` and ``BLACKDAGGER_BASICAUTH_PASSWORD``
from your protected runtime environment. The matching classic configuration
keys are ``isBasicAuth``, ``basicAuthUsername`` and ``basicAuthPassword``.

Keep credentials out of templates, terminal history, logs, screenshots and
version control. If the deployment uses TLS, configure both
``BLACKDAGGER_CERT_FILE`` and ``BLACKDAGGER_KEY_FILE``. See :doc:`config`
for the configuration file location and :doc:`api_token` for clients.

Portable browser access uses a separate :doc:`components/commands` flag.
Docker reads a mounted secret as described in :doc:`docker-compose`.
