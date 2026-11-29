.. _orluctl_auth:

orluctl auth
----------

Manages the credentials of the remote Mattermost instances

Synopsis
~~~~~~~~


Manages the credentials of the remote Mattermost instances

Options
~~~~~~~

::

  -h, --help   help for auth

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

* `orluctl <orluctl.rst>`_ 	 - Remote client for the Open Source, self-hosted Slack-alternative
* `orluctl auth clean <orluctl_auth_clean.rst>`_ 	 - Clean all credentials
* `orluctl auth current <orluctl_auth_current.rst>`_ 	 - Show current user credentials
* `orluctl auth delete <orluctl_auth_delete.rst>`_ 	 - Delete an credentials
* `orluctl auth list <orluctl_auth_list.rst>`_ 	 - Lists the credentials
* `orluctl auth login <orluctl_auth_login.rst>`_ 	 - Login into an instance
* `orluctl auth renew <orluctl_auth_renew.rst>`_ 	 - Renews a set of credentials
* `orluctl auth set <orluctl_auth_set.rst>`_ 	 - Set the credentials to use

