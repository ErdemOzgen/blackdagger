.. _Executors:

Executors
=========

.. contents::
    :local:

This reference covers the **classic engine**. Portable management uses
:doc:`components/blackdagger-yamls`. A classic executor can use external
programs, services or credentials. Availability in the registry does not
imply that a dependency is installed or verified on this host.

.. list-table::
   :header-rows: 1
   :widths: 37 63

   * - Classic executor
     - Purpose
   * - ``command``
     - Default command or script on the classic worker
   * - ``jq``
     - Process JSON data within a step
   * - ``subworkflow``
     - Invoke a child DAG through the classic ``run`` field
   * - ``docker``
     - A job in a container on an existing Docker engine
   * - ``http``, ``webhook``
     - HTTP integration or lifecycle notification
   * - ``mail``
     - Message delivery using configured mail settings
   * - ``ssh``, ``winrm``
     - Existing managed remote hosts. A WinRM adapter does not provide
       a Windows scheduler or a browser shell.
   * - ``terraform``, ``ansible``
     - Integrations with installed infrastructure tools

See :doc:`roadmap_features/01_executors` for the classic integration
reference and :doc:`roadmap_features/04_lifecycle_callbacks` for callbacks.
Treat external examples as reference material. Use the embedded library
for the offline walkthrough.

At :ref:`Examples`, you can find a collection of sample DAGs that demonstrate how to use executors.

.. _docker executor:

Running Docker Containers
-------------------------

The classic ``docker`` executor needs authorized access to a Docker engine.
The executor pulls an image by default. For local work, prepare a reviewed
image in advance and set ``pull: false``. Set ``autoRemove: true`` to request
cleanup after execution. See :ref:`Examples` for a local step.

Use ``container`` for container configuration such as environment entries
and ``host`` for host settings such as resource limits. Review the
permissions of the account running the classic scheduler. Leave the engine
socket and administrative ports out of the management container.
:doc:`docker` and :doc:`docker-compose` cover that separate image.

Making HTTP Requests
--------------------

The `http` executor allows us to make an arbitrary HTTP request. This can be useful for interacting with web services or APIs.

Behavior notes:

- URL is required. If URL cannot be resolved from the command/args, execution fails early with a clear validation error.
- Environment variable expansion is applied to command-derived method values, URL args, config body values, and query values.
- This makes lifecycle callback patterns (for example with ``handlerOn``) more reliable when values come from environment variables.

.. code-block:: yaml

   steps:
     - name: send POST request
       command: POST https://service.example.invalid/submit
       executor:
         type: http
         config:
           timeout: 10
           headers:
             Authorization: "Bearer $TOKEN"
           silent: true # If silent is true, it outputs response body only.
           query:
             key: "value"
           body: "post body"

Sending Webhooks
----------------

The ``webhook`` executor triggers external systems by sending HTTP requests with configurable method, headers, body, timeout, and accepted success status codes.

.. code-block:: yaml

   steps:
     - name: trigger deployment
       executor:
         type: webhook
         config:
           url: "https://example.org/hooks/deploy"
           method: "POST"
           timeout: 10
           headers:
             Authorization: "Bearer ${WEBHOOK_TOKEN}"
             Content-Type: "application/json"
           query:
             env: "prod"
           body: '{"service":"api","version":"1.2.3"}'
           successStatusCodes: [200, 202]
           silent: true

Running Terraform Commands
--------------------------

The ``terraform`` executor runs Terraform CLI commands for infrastructure workflows.

.. code-block:: yaml

   steps:
     - name: terraform_apply
       executor:
         type: terraform
         config:
           binary: terraform
           workingDir: ./infra
           init: true
           initArgs:
             - -upgrade
           subcommand: apply
           varFiles:
             - env/prod.tfvars
           vars:
             image_tag: "1.2.3"
             region: "us-east-1"
           targets:
             - module.app
           autoApprove: true
           env:
             TF_IN_AUTOMATION: "true"

Executing Ansible Playbooks
---------------------------

The ``ansible`` executor runs ``ansible-playbook`` for configuration management and deployment tasks.

.. code-block:: yaml

   steps:
     - name: run_ansible_playbook
       executor:
         type: ansible
         config:
           binary: ansible-playbook
           playbook: deploy/site.yml
           inventory: inventory/prod.ini
           tags:
             - deploy
             - app
           extraVars:
             image_tag: "1.2.3"
             environment: "prod"
           become: true
           forks: 20
           diff: true
           check: false
           env:
             ANSIBLE_STDOUT_CALLBACK: yaml

Sending Email
-------------

The `mail` executor can be used to send email. This can be useful for sending notifications or alerts.

Example:

.. code-block:: yaml

    smtp:
      host: "smtp.example.invalid"
      port: "587"
      username: "<username>"
      password: "<password>"
    
    params: RECIPIENT=XXX

    steps:
      - name: step1
        executor:
          type: mail
          config:
            to: <to address>
            from: <from address>
            subject: "Monthly summary ready"
            message: |
              The monthly summary is ready for review.
              Check the workflow history for the recorded result.

Executing jq Command
---------------------

The `jq` executor can be used to transform, query, and format JSON. This can be useful for working with JSON data in pipelines or for data processing.

Query Example
~~~~~~~~~~~~~

.. code-block:: yaml

    steps:
      - name: run query
        executor: jq
        command: '{(.id): .["10"].b}'
        script: |
          {"id": "sample", "10": {"b": 42}}

**Output:**

.. code-block:: json

    {
        "sample": 42
    }

Formatting JSON
~~~~~~~~~~~~~~~

.. code-block:: yaml

    steps:
      - name: format json
        executor: jq
        script: |
          {"id": "sample", "10": {"b": 42}}

**Output:**

.. code-block:: json

    {
        "10": {
            "b": 42
        },
        "id": "sample"
    }

.. _command-execution-over-ssh:

Command Execution over SSH
--------------------------

The classic ``ssh`` adapter uses a managed host, port, user and credential
configuration for a DAG step. Review endpoint identity, permissions and
the handling of output with the administrator of that installation. Keep
credentials out of checked-in DAGs and shared logs.

Command Execution over WinRM
----------------------------

The classic ``winrm`` adapter targets an existing managed Windows service.
It requires separate operating system configuration and access rights.
Verify transport and identity settings before use. This integration is
independent of the Windows x64 management executable. See :doc:`platforms`
for runtime coverage.
