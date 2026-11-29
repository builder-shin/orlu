.. _orluctl_team_modify:

orluctl team modify
-------------------

Modify teams

Synopsis
~~~~~~~~


Modify teams' privacy setting to public or private

::

  orluctl team modify [teams] [flag] [flags]

Examples
~~~~~~~~

::

    team modify myteam --private

Options
~~~~~~~

::

  -h, --help      help for modify
      --private   Modify team to be private.
      --public    Modify team to be public.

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

* `orluctl team <orluctl_team.rst>`_ 	 - Management of teams

