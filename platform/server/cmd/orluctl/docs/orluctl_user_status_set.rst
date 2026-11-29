.. _orluctl_user_status_set:

orluctl user status set
-----------------------

Set a user's status

Synopsis
~~~~~~~~


Set a user's presence status. Allowed values are online, away, dnd and offline.

::

  orluctl user status set [status] [flags]

Examples
~~~~~~~~

::

    # You can set the status of the currently authenticated user
    $ orluctl user status set away

    # You can set the status of a specific user
    $ orluctl user status set --user user@example.com dnd

    # You can set a "dnd" status that expires at a given time (ISO 8601)
    $ orluctl user status set --user user@example.com --dnd-end-time 2100-01-02T15:04:05-07:00 dnd

Options
~~~~~~~

::

      --dnd-end-time string   Optional. The time at which a "dnd" status expires, formatted as ISO 8601 (e.g. 2006-01-02T15:04:05-07:00). Only valid with the "dnd" status.
  -h, --help                  help for set
      --user string           Optional. The user (specified by email, username or ID) whose status to set. Defaults to the currently authenticated user. Required in local mode.

Options inherited from parent commands
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

::

      --config string                path to the configuration file (default "$XDG_CONFIG_HOME/orluctl/config")
      --disable-pager                disables paged output
      --insecure-sha1-intermediate   allows to use insecure TLS protocols, such as SHA-1
      --insecure-tls-version         allows to use TLS versions 1.0 and 1.1
      --json                         the output format will be in json format
      --local                        allows communicating with the server through a unix socket
      --quiet                        prevent orluctl to generate output for the commands
      --strict                       will only run commands if the orluctl version matches the server one
      --suppress-warnings            disables printing warning messages

SEE ALSO
~~~~~~~~

* `orluctl user status <orluctl_user_status.rst>`_ 	 - Get a user's status

