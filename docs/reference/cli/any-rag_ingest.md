## any-rag ingest

Ingest markdown files, directories or globs; "-" reads one document from stdin

### Synopsis

Ingest markdown into a collection. A directory is walked for .md and .markdown
files and documents are named by their path below it; a file is named by its
base name; a glob is expanded here (so quoting it works on every OS) and
documents are named by their path below the glob's fixed directory prefix.
"-" reads stdin as the document named by --path.

Without --prune ingest only adds and updates documents: removing a file and
re-running ingest leaves its document in the database ("any-rag delete").

--prune takes one folder and also removes the documents whose file is gone. It
removes only documents that an earlier --prune run of the same folder on the
same host ingested and whose content has not changed since, so the first run
removes nothing, and neither does a run after the folder moved.

Only a content change protects a document. A later change of its meta or links
does not, and neither does ingesting the same content from a second source.

One collection takes one --prune folder. It refuses a folder with no markdown
files, one with none of the files it synced into the collection before, one
with none of the paths any --prune run synced into it, and one with a file name
that is not valid UTF-8. A folder that shares a path with the synced one is not
refused and takes that document over. A subfolder that is unmounted or emptied
looks like deleted files, so run --dry-run first. --dry-run lists what would be
removed and writes nothing; it may list documents you are not allowed to
delete. --prune marks its documents with the internal_meta key "any-rag.folder"
(define it where internal_meta fields are configured).

```
any-rag ingest <path|glob|-> ... [flags]
```

### Options

```
      --collection string           target collection (required)
      --dry-run                     with --prune: list what would be removed, write nothing
  -h, --help                        help for ingest
      --internal-meta stringArray   set internal_meta key=value on every ingested document (repeatable)
      --link stringArray            link every ingested document to this existing <collection>/<path> (repeatable)
      --meta stringArray            set meta key=value on every ingested document (repeatable)
  -o, --output string               output format: text or json (default "text")
      --path string                 document path used for stdin (-) (default "stdin.md")
      --prune                       also remove the documents this folder synced whose file is gone
      --relation string             relation of the --link links: relates_to, builds_on, derived_from, contradicts, supersedes or see_also (default relates_to)
      --wait                        wait until the documents are embedded (--wait=false only queues them) (default true)
```

### Options inherited from parent commands

```
      --config string         path to a config file layered over the discovered ones (default: $ANY_RAG_CONFIG); discovery: user config dir, then .any-rag/ from $HOME down to the working directory, then $ANY_RAG_DIR
      --database-url string   database URL
      --log-format string     log format: text or json
      --log-level string      log level: debug, info, warn, error
      --tenant string         local tenant: the tenant of the local principal and, with sqlite, its own database file (ANY_RAG_TENANT wins over this flag)
```

### SEE ALSO

* [any-rag](any-rag.md)	 - RAG service, CLI and MCP server in a single binary

