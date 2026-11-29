.. _orluctl_config_reload:

orluctl config reload
---------------------

Reload the server configuration

Synopsis
~~~~~~~~


Reload the server configuration in case you want to new settings to be applied.

::

  orluctl config reload [flags]

Examples
~~~~~~~~

::

  config reload

Options
~~~~~~~

::

  -h, --help   help for reload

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

