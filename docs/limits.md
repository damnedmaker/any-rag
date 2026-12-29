# Limits

What any-rag does not do, or does only partly.

- **Markdown only.** A directory ingest takes `.md` and `.markdown` files. There is no PDF, office or image parsing and no OCR.
- **No connectors and no answers.** Documents arrive by CLI, MCP, HTTP upload, web upload or sync; nothing crawls other systems. Search returns passages with citations, not a written answer.
- **Files removed from disk stay indexed.** Plain ingest never removes documents; run `any-rag delete <collection>/<path>`, or sync with `any-rag ingest <folder> --prune`, which removes only documents an earlier `--prune` run of the same folder on the same host wrote and whose content has not changed since. Only a content change protects a document: a later change of its meta or links does not, nor does ingesting the same content from a second source. One collection takes one `--prune` folder: a folder with none of the paths synced that way is refused, while one sharing a path is accepted and takes that document over. A subfolder that is unmounted or emptied looks like deleted files, so run `--dry-run` first (it may list documents you are not allowed to delete).
- **The built-in model is small.** It runs on the CPU, a few texts a second, which suits laptops and small corpora. Use an [OpenAI-compatible embedder](guides/embedders.md) for more.
- **No search quality claim.** The only measurement is on a small set of this repository's own pages ([evaluation](eval/README.md)); there is no comparison with other systems.
- **No login means no access control.** Without `auth.oidc.issuer` every caller is the local principal. `serve` then listens on loopback only, unless you pass `--insecure`.
- **SQLite fits one writer.** Use Postgres with pgvector for a shared service or several replicas.
- **Sync is not a merge.** A push of a document that changed on the other side is a conflict, a pull lets the remote win, and `push --full` cannot send deletes that were already collected ([sync](guides/sync.md)).
- **The web UI does not delete documents.**
- **The overwrite guard is for MCP only.** The CLI and the HTTP API replace a document without asking.
- **Version 0.x.** Upgrades may change commands, tools and storage; migrations only go forward. Read the [changelog](../CHANGELOG.md) and take a backup first.
