## any-rag migrate down

Take the local database down to a schema version and exit

### Synopsis

Revert the migrations after <version> and exit. Run it with the release that
migrated the database, with the servers stopped, before installing the older
one. Data held only by the reverted schema is lost.

```
any-rag migrate down <version> [flags]
```

### Options

```
  -h, --help[=true|false]   help for down
```

### Options inherited from parent commands

```
      --config string         path to a config file layered over the discovered ones (default: $ANY_RAG_CONFIG); discovery: user config dir, then .any-rag/ from $HOME down to the working directory, then $ANY_RAG_DIR
      --database-url string   database URL
      --log-format string     log format: text or json
      --log-level string      log level: debug, info, warn, error
  -o, --output string         output format: text or json (default "text")
      --tenant string         local tenant: the tenant of the local principal and, with sqlite, its own database file (ANY_RAG_TENANT wins over this flag)
```

### SEE ALSO

* [any-rag migrate](any-rag_migrate.md)	 - Migrate the local database to the latest schema and exit

