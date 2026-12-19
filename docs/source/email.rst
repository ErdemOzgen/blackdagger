Sending Email Notifications
===========================

The classic runtime can notify a configured SMTP recipient on success
or failure. Keep credentials outside version control and check whether
logs may be shared before attaching them. The portable evidence export
is a local download and does not send email.

.. code-block:: yaml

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
      attachLogs: false

    # Info mail configuration
    infoMail:
      from: "ops@example.invalid"
      to: "ops@example.invalid"
      prefix: "[Info]"
      attachLogs: false

If you want to use the same settings for all DAGs, set them to the :ref:`base configuration`.
