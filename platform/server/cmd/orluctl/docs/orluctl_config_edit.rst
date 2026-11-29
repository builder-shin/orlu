.. _orluctl_config_edit:

orluctl config edit
-------------------

Edit the config

Synopsis
~~~~~~~~


Opens the editor defined in the EDITOR environment variable to modify the server's configuration and then uploads it

::

  orluctl config edit [flags]

Examples
~~~~~~~~

::

  config edit

Options
~~~~~~~

::

  -h, --help   help for edit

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

* `orluctl config <orluctl_config.rst>`_ 	 - Configuration

