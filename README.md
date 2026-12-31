# any-rag

Your coding agents search the notes, specs and decisions you wrote in Markdown, and cite the lines they used.

## Why

What was decided sits in files that an agent does not read, or reads whole. any-rag is one Go binary that splits Markdown into paragraphs, indexes them by meaning, keyword and the links between documents, and returns the matching passages with path and line range, to you on the command line or to an agent over MCP (Model Context Protocol). It starts as one SQLite file on a laptop and can grow into a shared service.

```mermaid
flowchart LR
  M[Markdown files] -->|ingest| R[any-rag]
  R --> DB[(SQLite or Postgres)]
  A[Agent] -->|MCP| R
  P[You] -->|CLI, web UI| R
  R -->|passages with citations| A
  L[Local database] <-->|push and pull| R
```

## What you get

- [Search by meaning, keyword and links](docs/concepts.md), each hit with a citation
- [MCP tools for agents](docs/quickstart/mcp-stdio.md) to search, read, store and link
- [Typed links between documents](docs/quickstart/links.md) and a graph of them
- [A laptop and a server in step](docs/guides/sync.md), with push, pull and bundles
- [OIDC logins, read and write groups per path, tenants](docs/guides/oidc-and-access.md)
- [One binary](docs/running/README.md): CLI, MCP, HTTP API and [web UI](docs/running/web-ui.md)

The web UI searching a small demo shop's documents:

![Web search for a refund question: the Refunds section of returns.md is the first hit, with the matching words highlighted](docs/images/search.png)

## Quick start

Install with Go (no cgo), from a [release zip](docs/running/install.md), or use the image `ghcr.io/damnedmaker/any-rag`:

    go install github.com/damnedmaker/any-rag/cmd/any-rag@latest

`any-rag self-update` replaces a release binary with the newest one, after checking its signature. Once a day the program looks for a newer release and says so on stderr; `update.notice: false` turns that off. [Update](docs/running/install.md#update)

Then, from a checkout of this repository ([step 1](docs/quickstart/local-cli.md); the first run downloads the 90 MB embedding model):

```sh
cd examples/local-cli
any-rag models pull
any-rag ingest notes --collection notes
any-rag search "how are hits cited" --collection notes
```

Next: [step 2, an agent over MCP](docs/quickstart/mcp-stdio.md).

### Check a release

From v0.32.0 the image, the Helm chart and the release files are signed by this repository's release workflow. With cosign 3, set the version you use; each command fails unless the signature matches:

```sh
version=0.32.0
signer="--certificate-identity=https://github.com/damnedmaker/any-rag/.github/workflows/release.yml@refs/tags/v$version"
issuer="--certificate-oidc-issuer=https://token.actions.githubusercontent.com"

cosign verify "$signer" "$issuer" "ghcr.io/damnedmaker/any-rag:$version"
cosign verify "$signer" "$issuer" "ghcr.io/damnedmaker/charts/any-rag:$version"

base="https://github.com/damnedmaker/any-rag/releases/download/v$version"
curl -fsSLO "$base/checksums.txt" -O "$base/checksums.txt.sigstore.json"
cosign verify-blob "$signer" "$issuer" --bundle checksums.txt.sigstore.json checksums.txt
```

Then `sha256sum --check --ignore-missing checksums.txt` checks the zips and software lists (`*.sbom.json`) you downloaded. The image carries its software list as a BuildKit SBOM attestation.

## When not to use it

- Your documents are PDFs, scans or office files: any-rag reads Markdown only.
- You want connectors that pull from other services, or a chat interface that writes answers.
- You need to embed a large corpus and have no embedding API: the built-in model suits small ones.
- You need access control and have no OIDC provider.

The full list is in [limits](docs/limits.md).

## Documentation

- [The path](docs/README.md): seven steps, from one folder on a laptop to Kubernetes
- [Concepts](docs/concepts.md), [access and tenants](docs/access.md) and [limits](docs/limits.md)
- Reference: [configuration](docs/reference/config.md), [CLI](docs/reference/cli/any-rag.md), [HTTP API](docs/reference/openapi.yaml)
- [Examples](examples)

## Other any projects

- [any-sdd](https://github.com/damnedmaker/any-sdd): plans, open questions and progress of agent work
- [any-secrets](https://github.com/damnedmaker/any-secrets): agents put passwords into encrypted files without seeing them
- [any-agents-session-operator](https://github.com/damnedmaker/any-agents-session-operator): Claude Code sessions as Kubernetes objects
- [any-agents-matrix-connector](https://github.com/damnedmaker/any-agents-matrix-connector): talk to those sessions from a Matrix room
- [any-skills](https://github.com/damnedmaker/any-skills): serves skills to agents over MCP

## Development

    mise install
    mise run lint
    mise run test
    mise run check:hygiene

## License

Apache-2.0, see [LICENSE](LICENSE).
