.. _API Token:

Classic API tokens
==================

For a permitted classic API client, set ``BLACKDAGGER_IS_AUTHTOKEN=1``
and provision ``BLACKDAGGER_AUTHTOKEN`` through the protected service
environment. The corresponding configuration keys are ``isAuthToken`` and
``authToken``. An empty token is invalid.

The client sends its bearer token in the Authorization header for
:doc:`rest`. Keep the token out of URLs, command histories and shared files.
For interactive browser access to the same instance, configure :doc:`auth`
as well. With both methods enabled, a valid Basic login or a valid bearer
credential can authenticate a request. They are separate credentials.

After rotation, restart the configured service and check that the old
credential is rejected. The portable HTTP MCP key, browser password and
Web Kit grants have separate lifecycles. See :doc:`components/api`.
