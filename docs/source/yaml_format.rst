.. _Yaml Format:

YAML Format
============

This page covers **classic DAG files** for Linux and macOS. For the
portable editor, see :doc:`components/blackdagger-yamls`. Classic ``run``
selects a sub-workflow. Portable structured steps use ``action`` and
``with``. Check the edition before moving a definition.

See :doc:`roadmap_features/03_imports` for nested classic imports and
:doc:`roadmap_features/04_lifecycle_callbacks` for lifecycle callbacks.

.. contents::
    :local:

All Available Fields for DAGs
-------------------------------

Use these fields at the top level of a classic workflow.

- ``name``: The name of the DAG, which is optional. The default name is the name of the file.
- ``description``: A brief description of the DAG.
- ``imports``: A list of DAG files to import for modular workflow composition.
- ``schedule``: The execution schedule of the DAG in Cron expression format.
- ``group``: The group name to organize DAGs, which is optional.
- ``tags``: Free tags that can be used to categorize DAGs, separated by commas.
- ``env``: Environment variables that can be accessed by the DAG and its steps.
- ``logDir`` overrides the workflow log directory. See :doc:`config` for the active layout.
- ``timeoutSec`` sets the workflow timeout in seconds.
- ``functions`` defines reusable commands for steps using ``call``.
- ``smtp``, ``errorMail`` and ``infoMail`` supply the :doc:`email` settings.
- ``restartWaitSec``: The number of seconds to wait after the DAG process stops before restarting it.
- ``histRetentionDays``: The number of days to retain execution history (not for log files).
- ``delaySec``: The interval time in seconds between steps.
- ``maxActiveRuns``: The maximum number of parallel running steps.
- ``params``: The default parameters that can be referred to by ``$1``, ``$2``, and so on.
- ``preconditions``: The conditions that must be met before a DAG or step can run.
- ``mailOn``: Whether to send an email notification when a DAG or step fails or succeeds.
- ``MaxCleanUpTimeSec``: The maximum time to wait after sending a TERM signal to running steps before killing them.
- ``handlerOn``: The command to execute when a DAG or step succeeds, fails, cancels, or exits.
- ``steps``: A list of steps to execute in the DAG.

The classic server reads ``config.yaml``. Use ``base.yaml`` for shared
DAG defaults, such as a log directory or environment. See :doc:`config`
for the home, legacy and XDG layouts. For concurrency within one DAG,
see :doc:`roadmap_features/07_parallel_same_dag`.

The following example combines the workflow fields.

.. code-block:: yaml

    name: DAG name
    description: run a DAG
    schedule: "0 * * * *"
    group: DailyJobs
    tags: example
    env:
      - LOG_DIR: ${HOME}/logs
      - PATH: /usr/local/bin:${PATH}
    logDir: ${LOG_DIR}
    restartWaitSec: 60
    histRetentionDays: 3
    delaySec: 1
    maxActiveRuns: 1
    params: param1 param2
    preconditions:
      - condition: "`echo $2`"
        expected: "param2"
    mailOn:
      failure: true
      success: true
    MaxCleanUpTimeSec: 300
    handlerOn:
      success:
        command: "echo succeed"
      failure:
        command: "echo failed"
      cancel:
        command: "echo canceled"
      exit:
        command: "echo finished"
    steps:
      - name: example
        command: echo ready


All Available Fields for Steps
--------------------------------

Choose a command, script, function call or sub-workflow, then specify its
dependencies and completion policy.

- ``name``: The name of the step.
- ``description``: A brief description of the step.
- ``dir``: The working directory for the step.
- ``executor``: The executor to use for the DAG. More details can be found in the :ref:`Executors` section.
- ``command``: The command and parameters to execute.
- ``stdout``: The file to which the standard output is written.
- ``output``: The variable to which the result is written.
- ``script``: The script to execute.
- ``signalOnStop``: The signal name (e.g., ``SIGINT``) to be sent when the process is stopped.
- ``mailOnError`` enables a failure notification for this step.
- ``stderr`` sends standard error to the specified file.
- ``call`` invokes a named function with its argument map.
- ``run`` selects a child DAG. Pass child parameters with ``params``.
- ``continueOn``: Whether to continue to the next step, regardless of whether the step failed or not or the preconditions are met or not.
- ``retryPolicy``: The retry policy for the step.
- ``repeatPolicy``: The repeat policy for the step.
- ``preconditions``: The conditions that must be met before a step can run.
- ``depends``: The step depends on the other step.

Example:

.. code-block:: yaml

    steps:
      - name: prepare
        command: echo ready
      - name: some task
        description: some task
        dir: ${HOME}/logs
        command: bash
        stdout: /tmp/outfile
        output: RESULT_VARIABLE
        script: |
          echo "any script"
        signalOnStop: "SIGINT"
        mailOnError: false
        continueOn:
          failure: true
          skipped: true
        retryPolicy:
          limit: 2
          intervalSec: 5
        repeatPolicy:
          repeat: true
          intervalSec: 60
        preconditions:
          - condition: "`echo $1`"
            expected: "param1"
        depends:
          - prepare

Minimal DAG Definition
-----------------------

The minimal DAG definition is as simple as follows.

.. code-block:: yaml

  steps:
    - name: step 1
      command: echo hello
    - name: step 2
      command: echo world
      depends:
        - step 1

Importing DAG Files
-------------------

You can compose modular workflows by importing one or more DAG files with the ``imports`` field.

Imported files currently contribute their ``steps`` and ``functions`` definitions, and nested imports are supported. Circular imports are rejected.

Validation behavior:

- Circular import chains are rejected.
- Duplicate merge paths from nested imports are rejected to prevent ambiguous composition.
- Import paths can be written without extension and resolve using workflow file conventions.

.. code-block:: yaml

  # main_workflow.yaml
  name: modular-workflow
  imports:
    - ./common_steps
    - ./notify_steps

  steps:
    - name: run_pipeline
      command: echo "running"
      depends:
        - validate_data

.. code-block:: yaml

  # common_steps.yaml
  steps:
    - name: prepare_data
      command: echo "preparing"
    - name: validate_data
      command: echo "validating"
      depends:
        - prepare_data

.. code-block:: yaml

  # notify_steps.yaml
  steps:
    - name: notify
      command: echo "done"
      depends:
        - run_pipeline

The blocks above show complete contents for each imported workflow file.

.. _specifying working dir:

Specifying Working Directory
------------------------------

.. code-block:: yaml

  steps:
    - name: step 1
      dir: /path/to/working/directory
      command: some command

Running Arbitrary Code Snippets
-------------------------------

``script`` field provides a way to run arbitrary snippets of code in any language.

.. code-block:: yaml

  steps:
    - name: step 1
      command: "bash"
      script: |
        cd /tmp
        echo "hello world" > hello
        cat hello
      output: RESULT
    - name: step 2
      command: echo ${RESULT} # hello world
      depends:
        - step 1

Defining Environment Variables
-------------------------------

You can define environment variables and refer to them using the ``env`` field.

.. code-block:: yaml

  env:
    - SOME_DIR: ${HOME}/batch
    - SOME_FILE: ${SOME_DIR}/some_file
  steps:
    - name: some task in some dir
      dir: ${SOME_DIR}
      command: python main.py ${SOME_FILE}

Defining and Using Parameters
------------------------------

You can define parameters using the ``params`` field and refer to each parameter as $1, $2, etc. Parameters can also be command substitutions or environment variables. It can be overridden by the ``--params=`` parameter of the ``start`` command.

.. code-block:: yaml

  params: param1 param2
  steps:
    - name: some task with parameters
      command: python main.py $1 $2

Named parameters are also available as follows.

.. code-block:: yaml

  params: ONE=1 TWO=`echo 2`
  steps:
    - name: some task with parameters
      command: python main.py $ONE $TWO

Using Command Substitution
--------------------------

You can use command substitution in field values. I.e., a string enclosed in backquotes (`) is evaluated as a command and replaced with the result of standard output.

.. code-block:: yaml

  env:
    TODAY: "`date '+%Y%m%d'`"
  steps:
    - name: hello
      command: "echo hello, today is ${TODAY}"

Adding Conditional Logic
------------------------

Sometimes you have parts of a DAG that you only want to run under certain conditions. You can use the ``preconditions`` field to add conditional branches to your DAG.

For example, the task below only runs on the first date of each month.

.. code-block:: yaml

  steps:
    - name: A monthly task
      command: monthly.sh
      preconditions:
        - condition: "`date '+%d'`"
          expected: "01"

If you want the DAG to continue to the next step regardless of the step's conditional check result, you can use the ``continueOn`` field:

.. code-block:: yaml

  steps:
    - name: A monthly task
      command: monthly.sh
      preconditions:
        - condition: "`date '+%d'`"
          expected: "01"
      continueOn:
        skipped: true

Use regex in conditions:

.. code-block:: yaml

  steps:
    - name: monthly task
      command: monthly.sh
      preconditions:
        - condition: "`date '+%d'`"
          expected: "re:0[1-9]" # Run only if the day is between 01 and 09

User Defined Functions
-----------------------

You can define functions in the DAG file and call them in steps. The ``params`` field is required for functions. The ``args`` field is used to pass arguments to functions. The arguments can be command substitutions or environment variables.

.. code-block:: yaml

  functions:
    - name: my_function
      params: param1 param2
      command: python main.py $param1 $param2

  steps:
    - name: step 1
      call:
        function: my_function
        args:
          param1: 1
          param2: 2

Setting Environment Variables with Standard Output
---------------------------------------------------

The ``output`` field can be used to set an environment variable with standard output. Leading and trailing space will be trimmed automatically. The environment variables can be used in subsequent steps.

.. code-block:: yaml

  steps:
    - name: step 1
      command: "echo foo"
      output: FOO # will contain "foo"

Redirecting Stdout and Stderr
-----------------------------

The `stdout` field can be used to write standard output to a file.

.. code-block:: yaml

  steps:
    - name: create a file
      command: "echo hello"
      stdout: "/tmp/hello" # the content will be "hello\n"

The `stderr` field allows to redirect stderr to other file without writing to the normal log file.

.. code-block:: yaml

  steps:
    - name: output error file
      command: "echo error message >&2"
      stderr: "/tmp/error.txt"


Adding Lifecycle Hooks
----------------------

It is often desirable to take action when a specific event happens, for example, when a DAG fails. To achieve this, you can use `handlerOn` fields.

.. code-block:: yaml

  handlerOn:
    failure:
      command: notify_error.sh
    exit:
      command: cleanup.sh
  steps:
    - name: A task
      command: main.sh

You can also use executors in lifecycle hooks. For HTTP callbacks, prefer the
``webhook`` executor because URL, method, headers, and body are explicit in
the executor config.

.. code-block:: yaml

  handlerOn:
    success:
      executor:
        type: webhook
        config:
          url: "${CALLBACK_URL}"
          method: "POST"
          headers:
            Content-Type: "application/json"
          body: '{"status":"COMPLETED"}'
    failure:
      executor:
        type: webhook
        config:
          url: "${CALLBACK_URL}"
          method: "POST"
          headers:
            Content-Type: "application/json"
          body: '{"status":"FAILED"}'

Repeating a Task at Regular Intervals
-------------------------------------

If you want a task to repeat execution at regular intervals, you can use the `repeatPolicy` field. If you want to stop the repeating task, you can use the `stop` command to gracefully stop the task.

.. code-block:: yaml

  steps:
    - name: A task
      command: main.sh
      repeatPolicy:
        repeat: true
        intervalSec: 60

Scheduling a DAG with Cron Expression
--------------------------------------

You can use the `schedule` field to schedule a DAG with Cron expression.

.. code-block:: yaml

  schedule: "5 4 * * *" # Run at 04:05.
  steps:
    - name: scheduled job
      command: job.sh

See :ref:`scheduler configuration` for more details.
