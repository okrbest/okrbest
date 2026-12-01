.. _mmctl_import_process:

mmctl import process
--------------------

Start an import job

Synopsis
~~~~~~~~


Start an import job

::

  mmctl import process [importname] [flags]

Examples
~~~~~~~~

::

    import process 35uy6cwrqfnhdx3genrhqqznxc_import.zip

Options
~~~~~~~

::

      --bypass-upload[=true|false]     If this is set, the file is not processed from the server, but rather directly read from the filesystem. Works only in --local mode.
      --extract-content[=true|false]   If this is set, document attachments will be extracted and indexed during the import process. It is advised to disable it to improve performance. (default true)
  -h, --help[=true|false]              help for process
      --workers int                    The number of concurrent import worker goroutines. Controls database load during import. When set to 0 (default), uses the number of CPUs available. Maximum allowed is 4x the CPU count.

Options inherited from parent commands
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

::

      --config string                             path to the configuration file (default "$XDG_CONFIG_HOME/mmctl/config")
      --disable-pager[=true|false]                disables paged output
      --insecure-sha1-intermediate[=true|false]   allows to use insecure TLS protocols, such as SHA-1
      --insecure-tls-version[=true|false]         allows to use TLS versions 1.0 and 1.1
      --json[=true|false]                         the output format will be in json format
      --local[=true|false]                        allows communicating with the server through a unix socket
      --quiet[=true|false]                        prevent mmctl to generate output for the commands
      --strict[=true|false]                       will only run commands if the mmctl version matches the server one
      --suppress-warnings[=true|false]            disables printing warning messages

SEE ALSO
~~~~~~~~

* `mmctl import <mmctl_import.rst>`_ 	 - Management of imports

