.. _orluctl_oauth_list:

orluctl oauth list
------------------

List OAuth2 apps

Synopsis
~~~~~~~~


list all OAuth2 apps

::

  orluctl oauth list [flags]

Examples
~~~~~~~~

::

    oauth list

Options
~~~~~~~

::

  -h, --help           help for list
      --page int       Page number to fetch for the list of OAuth2 apps
      --per-page int   Number of OAuth2 apps to be fetched (default 200)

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

* `orluctl oauth <orluctl_oauth.rst>`_ 	 - Management of OAuth2 apps

