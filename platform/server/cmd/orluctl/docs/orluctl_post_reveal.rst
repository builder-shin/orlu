.. _orluctl_post_reveal:

orluctl post reveal
-------------------

Reveal a post

Synopsis
~~~~~~~~


Reveal a post

::

  orluctl post reveal [post] [flags]

Examples
~~~~~~~~

::

    post reveal udjmt396tjghi8wnsk3a1qs1sw

Options
~~~~~~~

::

  -h, --help   help for reveal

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

* `orluctl post <orluctl_post.rst>`_ 	 - Management of posts

