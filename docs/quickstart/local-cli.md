# Quickstart: local CLI

Builds on: nothing

New here: one command-line tool that indexes a folder of Markdown and searches it.

One binary, one SQLite file, no server. It needs the `any-rag` binary (see [the README](../../README.md#quick-start)), a checkout of this repository and, once, a download of about 90 MB: the embedding model (MiniLM), which turns text into vectors for search by meaning and runs inside the process. What any-rag does not do is in [limits](../limits.md).

A collection is a named set of documents. The example config declares the collection `notes`, which is created on first use. Ingest (store and index) the sample notes, then search them:

```sh ci
cd examples/local-cli
any-rag models pull
any-rag ingest notes --collection notes
any-rag search "how are hits cited" --collection notes
```

Check the config and see what was stored (a job is the background work that embeds a new document):

```sh ci
any-rag config validate
any-rag collections list
any-rag jobs list
```

Each hit prints a score, `collection/path:first-last` line range and snippet. Use `-o json` for scripts, `--methods lexical` to skip the vector side, and `any-rag get notes/hello.md` for a document's metadata.

Ingest and search as they look on a small demo shop:

![Terminal: ingesting the folder help into the collection help](../images/cli-ingest.svg)

```text
$ any-rag ingest help --collection help
ingested 3 files into help, 1 jobs
```

![Terminal: a search about getting money back prints three hits with score, path, line range and snippet](../images/cli-search.svg)

```text
$ any-rag search "when do I get my money back" --collection help --k 3
0.0328	help/returns.md:9-9	The refund goes back to the card you paid with, within five working days after the parcel arrives. Shipping costs are not refunded.
0.0320	help/payments.md:9-9	A gift card can pay for the whole order or a part of it. A refund of such an order goes back to the card.
0.0161	help/returns.md:5-5	Ask for a return within 30 days of delivery. Print the label from your order page and drop the parcel at any pickup point.
```

## Layered config

The config above is [`examples/local-cli/.any-rag/config.yaml`](../../examples/local-cli/.any-rag/config.yaml), found by discovery: any-rag merges the user-level file, every `.any-rag/config.yaml` and `.any-rag/*.config.yaml` from `$HOME` down to the working directory, `$ANY_RAG_DIR`, then `--config` or `$ANY_RAG_CONFIG`, so a project file can add or override just a few keys. Add a collection from a second file and check the merged result (`config show` lists the merged files on stderr):

```sh ci
cat > .any-rag/extra.config.yaml <<'YAML'
collections:
  - name: scratch
    embedder: minilm
YAML
any-rag config show 2>&1 | grep -q "scratch"
any-rag config validate
```

`./any-rag.yaml` is not discovered. See the [configuration reference](../reference/config.md).

Next: [step 2, an agent over MCP](mcp-stdio.md). The ideas behind it are in [concepts](../concepts.md). Every flag is in the [CLI reference](../reference/cli/any-rag.md).
