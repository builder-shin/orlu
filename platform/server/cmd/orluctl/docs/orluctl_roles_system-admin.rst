.. _orluctl_roles_system-admin:

orluctl roles system-admin
--------------------------

Set a user as system admin

Synopsis
~~~~~~~~


Make some users system admins.

::

  orluctl roles system-admin [users] [flags]

Examples
~~~~~~~~

::

    # You can make one user a sysadmin
    $ orluctl roles system-admin john_doe

    # Or promote multiple users at the same time
    $ orluctl roles system-admin john_doe jane_doe

Options
~~~~~~~

::

  -h, --help   help for system-admin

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

* `orluctl roles <orluctl_roles.rst>`_ 	 - Manage user roles

