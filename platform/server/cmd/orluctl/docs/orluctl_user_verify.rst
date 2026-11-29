.. _orluctl_user_verify:

orluctl user verify
-------------------

Mark user's email as verified

Synopsis
~~~~~~~~


Mark user's email as verified without requiring user to complete email verification path.

::

  orluctl user verify [users] [flags]

Examples
~~~~~~~~

::

    user verify user1

Options
~~~~~~~

::

  -h, --help   help for verify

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

* `orluctl user <orluctl_user.rst>`_ 	 - Management of users

