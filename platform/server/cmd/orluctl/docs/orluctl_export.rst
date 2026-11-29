.. _orluctl_export:

orluctl export
------------

Management of exports

Synopsis
~~~~~~~~


Management of exports

Options
~~~~~~~

::

  -h, --help   help for export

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
* `orluctl export create <orluctl_export_create.rst>`_ 	 - Create export file
* `orluctl export delete <orluctl_export_delete.rst>`_ 	 - Delete export file
* `orluctl export download <orluctl_export_download.rst>`_ 	 - Download export files
* `orluctl export generate-presigned-url <orluctl_export_generate-presigned-url.rst>`_ 	 - Generate a presigned url for an export file. This is helpful when an export is big and might have trouble downloading from the Mattermost server.
* `orluctl export job <orluctl_export_job.rst>`_ 	 - List, show and cancel export jobs
* `orluctl export list <orluctl_export_list.rst>`_ 	 - List export files

