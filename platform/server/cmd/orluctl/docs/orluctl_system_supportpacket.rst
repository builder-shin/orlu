.. _orluctl_system_supportpacket:

orluctl system supportpacket
--------------------------

Download a Support Packet

Synopsis
~~~~~~~~


Generate and download a Support Packet of the server to share it with Mattermost Support

::

  orluctl system supportpacket [flags]

Examples
~~~~~~~~

::

    system supportpacket

Options
~~~~~~~

::

  -h, --help                 help for supportpacket
  -o, --output-file string   Define the output file name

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

* `orluctl system <orluctl_system.rst>`_ 	 - System management

