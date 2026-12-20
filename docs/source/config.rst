.. _Configuration Options:

Classic configuration
=====================

These settings apply to the classic CLI, server and scheduler. The portable
application uses :doc:`components/commands` and :doc:`components/storage`.

Directory selection
-------------------

The classic resolver checks ``BLACKDAGGER_HOME`` first, then an existing
``~/.blackdagger`` directory. For either layout that directory holds
``config.yaml``, ``base.yaml``, ``dags/``, ``data/``, ``logs/``,
``logs/admin/`` and ``suspend/``.

Otherwise the configuration root is ``blackdagger`` under ``XDG_CONFIG_HOME``
or ``~/.config``. It contains ``config.yaml``, ``base.yaml`` and ``dags/``.
The data root is ``blackdagger`` under the XDG data home. It contains
``history/``, ``logs/``, ``logs/admin/`` and ``suspend/``. Directory
overrides below take precedence. Check the actual paths before migrating.

.. contents::
    :local:

.. _Environment Variables:

Environment Variables
----------------------

The following variables configure the classic process. Paths shown are typical Linux XDG defaults.

- ``BLACKDAGGER_HOST`` (``127.0.0.1``): The host to bind the server to.
- ``BLACKDAGGER_PORT`` (``8080``): The port to bind the server to.
- ``BLACKDAGGER_DAGS_DIR`` (``$HOME/.config/blackdagger/dags``): The directory containing the DAGs.
- ``BLACKDAGGER_IS_BASICAUTH`` (``0``): Set to 1 to enable basic authentication.
- ``BLACKDAGGER_BASICAUTH_USERNAME`` (``""``): The username to use for basic authentication.
- ``BLACKDAGGER_BASICAUTH_PASSWORD`` (``""``): The password to use for basic authentication.
- ``BLACKDAGGER_ADMIN_USERNAME`` (``""``): Optional dedicated administrator username for ``/system-terminal`` when ``BLACKDAGGER_GOTTY_ENABLED=true``. When set together with ``BLACKDAGGER_ADMIN_PASSWORD``, regular BasicAuth operators receive ``403 Forbidden`` on ``/system-terminal`` and every allow/deny decision is written to ``<BLACKDAGGER_ADMIN_LOG_DIR>/system-terminal-audit.jsonl``.
- ``BLACKDAGGER_ADMIN_PASSWORD`` (``""``): Optional dedicated administrator password paired with ``BLACKDAGGER_ADMIN_USERNAME``.
- ``BLACKDAGGER_LOG_DIR`` (``$HOME/.local/share/blackdagger/logs``): The directory where logs will be stored.
- ``BLACKDAGGER_DATA_DIR`` (``$HOME/.local/share/blackdagger/history``): The directory where application data will be stored.
- ``BLACKDAGGER_SUSPEND_FLAGS_DIR`` (``$HOME/.local/share/blackdagger/suspend``): The directory containing DAG suspend flags.
- ``BLACKDAGGER_ADMIN_LOG_DIR`` (``$HOME/.local/share/blackdagger/logs/admin``): The directory where admin logs will be stored.
- ``BLACKDAGGER_BASE_CONFIG`` (``$HOME/.config/blackdagger/base.yaml``): The path to the base configuration file.
- ``BLACKDAGGER_NAVBAR_COLOR`` (``""``): The color to use for the navigation bar. E.g., ``red`` or ``#ff0000``.
- ``BLACKDAGGER_NAVBAR_TITLE`` (``BLACKDAGGER``): The title to display in the navigation bar. E.g., ``BLACKDAGGER - PROD`` or ``BLACKDAGGER - DEV``
- ``BLACKDAGGER_EXECUTABLE`` selects the classic executable for child invocations.
- ``BLACKDAGGER_LOG_ENCODING_CHARSET`` selects the character encoding for viewing classic logs.
- ``BLACKDAGGER_WORK_DIR`` sets the default working directory. See :ref:`specifying working dir`.
- ``BLACKDAGGER_IS_AUTHTOKEN`` and ``BLACKDAGGER_AUTHTOKEN`` configure :doc:`api_token`.
- ``BLACKDAGGER_API_BASE_URL`` selects the classic API prefix, normally ``/api/v1``.
- ``BASE_PATH`` sets the server base path.
- ``BLACKDAGGER_LATEST_STATUS`` controls the latest-status-today option.
- ``BLACKDAGGER_CERT_FILE``: The path to the SSL certificate file.
- ``BLACKDAGGER_KEY_FILE`` : The path to the SSL key file.
- ``BLACKDAGGER_SKIP_INITIAL_DAG_PULLS``: Defaults to true. The server skips initial DAG downloads.
- ``BLACKDAGGER_DAG_REPO`` sets the classic repository prefix. Keep initial pulls disabled for offline use.
- ``BLACKDAGGER_LOG_FORWARDING_ENABLED``: Set to 1 to enable centralized log forwarding.
- ``BLACKDAGGER_LOG_FORWARDING_SINK_TYPE``: Log forwarding sink type. Current MVP supports ``http``.
- ``BLACKDAGGER_LOG_FORWARDING_HTTP_URL``: HTTP endpoint URL used to forward log lines.
- ``BLACKDAGGER_LOG_FORWARDING_TIMEOUT_SEC``: HTTP timeout in seconds for log forwarding requests.
- ``BLACKDAGGER_LOG_FORWARDING_INCLUDE_STEP_OUTPUT``: Set to 1 to include step stdout and stderr files in forwarding.
- ``BLACKDAGGER_LOG_FORWARDING_QUEUE_SIZE``: Async queue size for buffered log forwarding.
- ``BLACKDAGGER_LOG_FORWARDING_MAX_RETRIES``: Maximum retry attempts per forwarded log record.
- ``BLACKDAGGER_LOG_FORWARDING_INITIAL_BACKOFF_MS``: Initial retry backoff in milliseconds.
- ``BLACKDAGGER_LOG_FORWARDING_MAX_BACKOFF_MS``: Maximum retry backoff in milliseconds.
- ``BLACKDAGGER_LOG_FORWARDING_MONITOR_ENABLED``: Set to 1 to expose a local health and metrics endpoint for log forwarding.
- ``BLACKDAGGER_LOG_FORWARDING_SOURCES_DIRECTORY`` selects the optional metadata directory for the drop count.
- ``BLACKDAGGER_LOG_FORWARDING_MONITOR_HOST``: Host address used by the local monitor endpoint.
- ``BLACKDAGGER_LOG_FORWARDING_MONITOR_PORT``: Port number used by the local monitor endpoint.
- ``BLACKDAGGER_LOG_FORWARDING_MONITOR_BASE_PATH``: Base path for monitor endpoints (for example, ``/log-forwarding``).

Config file
-----------

Place ``config.yaml`` in the resolved configuration directory. The following
field reference uses placeholders. Set only the fields needed for your
deployment and keep secrets outside source control.

.. code-block:: yaml

    host: <hostname for web UI address>                          # default: 127.0.0.1
    port: <port number for web UI address>                       # default: 8080

    # path to the DAGs directory
    dags: <the location of DAG configuration files>              # default: ${BLACKDAGGER_HOME}/dags

    # Web UI Color & Title
    navbarColor: <ui header color>                               # header color for web UI (e.g. "#ff0000")
    navbarTitle: <ui title text>                                 # header title for web UI (e.g. "PROD")

    # Basic Auth
    isBasicAuth: <true|false>                                    # enables basic auth
    basicAuthUsername: <username for basic auth of web UI>       # basic auth user
    basicAuthPassword: <password for basic auth of web UI>       # basic auth password

    # API Token
    isAuthToken: <true|false>                                    # enables API token
    authToken: <token for API access>                            # API token

    # Base Config
    baseConfig: <base DAG config path>                           # default: base.yaml in the configuration directory

    # Working Directory
    workDir: <working directory for DAGs>                        # default: DAG location

    # DAG Configuration
    skipInitialDAGPulls: <true|false>                            # skip initial DAG pulls
    dagRepo: <DAG repository prefix>                             # used only for configured pulls

    # Centralized log forwarding (MVP)
    logForwarding:
      enabled: <true|false>                                    # enables central log forwarding
      sinkType: http                                            # supported: http
      httpURL: https://logs.example.com/ingest                  # destination endpoint
      timeoutSec: 5                                             # request timeout in seconds
      includeStepOutput: <true|false>                           # include stdout/stderr files
      queueSize: 256                                             # async buffer size
      maxRetries: 3                                              # retry attempts per log record
      initialBackoffMS: 100                                      # first retry delay (ms)
      maxBackoffMS: 2000                                         # max retry delay (ms)
      monitorEnabled: <true|false>                               # expose local monitor endpoints
      monitorHost: 127.0.0.1                                     # monitor bind host
      monitorPort: 8091                                          # monitor bind port
      monitorBasePath: /log-forwarding                           # monitor base path
      headers:
        Authorization: "Bearer <token>"                      # optional HTTP headers

    # SSL Configuration
    tls:
        certFile: <path to SSL certificate file>
        keyFile: <path to SSL key file>

.. _Host and Port Configuration:

Server's Host and Port Configuration
-------------------------------------

To specify the host and port for running the BLACKDAGGER server, there are a couple of ways to do it.

The first way is to specify the ``BLACKDAGGER_HOST`` and ``BLACKDAGGER_PORT`` environment variables. For example, you could run the following command:

.. code-block:: sh

    BLACKDAGGER_PORT=8000 blackdagger server

The second way is to use the ``--host`` and ``--port`` options when running the ``blackdagger server`` command. For example:

.. code-block:: sh

    blackdagger server --port=8000

See :ref:`Environment Variables` for more information.

.. _base configuration:

Base Configuration for all DAGs
---------------------------------

The shared ``base.yaml`` lives in the configuration directory by default.
Set ``BLACKDAGGER_BASE_CONFIG`` to select a different file.
The following example illustrates common defaults.

.. code-block:: yaml

    # directory path to save logs from standard output
    logDir: /path/to/stdout-logs/

    # history retention days (default: 30)
    histRetentionDays: 3

    # Email notification settings
    mailOn:
      failure: true
      success: true

    # SMTP server settings
    smtp:
      host: "smtp.example.invalid"
      port: "587"
      username: "<username>"
      password: "<password>"

    # Error mail configuration
    errorMail:
      from: "ops@example.invalid"
      to: "ops@example.invalid"
      prefix: "[Error]"

    # Info mail configuration
    infoMail:
      from: "ops@example.invalid"
      to: "ops@example.invalid"
      prefix: "[Info]"

Centralized Log Forwarding (MVP)
--------------------------------

Forwarding, step output and the monitor are disabled by default. When you use an approved destination, review the data policy and keep step output disabled unless the recipient needs it. The following settings describe the optional forwarder.

.. code-block:: yaml

    logForwarding:
      enabled: true
      sinkType: http
      httpURL: https://logs.example.com/ingest
      timeoutSec: 5
      includeStepOutput: false
      queueSize: 256
      maxRetries: 3
      initialBackoffMS: 100
      maxBackoffMS: 2000
      monitorEnabled: true
      monitorHost: 127.0.0.1
      monitorPort: 8091
      monitorBasePath: /log-forwarding
      headers:
        Authorization: "Bearer <token>"

When monitor is enabled, the command process exposes these endpoints:

- ``<monitorBasePath>/health``
- ``<monitorBasePath>/metrics`` (JSON)
- ``<monitorBasePath>/metrics/prometheus`` (Prometheus text format)

You can also request Prometheus format from ``<monitorBasePath>/metrics`` using
``?format=prometheus``.

When retries, queue drops, or terminal delivery failures occur, the command logger emits structured events with:

- ``event=log_forwarding_retry``
- ``event=log_forwarding_drop``
- ``event=log_forwarding_failed``

For a local Sources summary the existing forwarder can publish its drop
count through ``logForwarding.sourcesDirectory``. See
:doc:`components/github-infra` for the data model. This option does not
enable a monitor or add a new listener.
