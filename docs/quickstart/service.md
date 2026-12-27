# Quickstart: service and container

Builds on: [step 2](mcp-stdio.md)

New here: one long-running server (`any-rag serve`) that several clients reach over HTTP, instead of one process per command.

The release image `ghcr.io/szymonrychu/any-rag` (multi-arch, non-root, MiniLM baked in) runs `any-rag serve` on port 8080. CI checks the compose file against the snapshot image (`mise run check:compose IMAGE`) and runs the plain Docker block below verbatim against it.

With compose, the root [`docker-compose.yml`](../../docker-compose.yml) runs that image with API, MCP, web UI and worker (SQLite on a volume by default; the config is [`deploy/any-rag.yaml`](../../deploy/any-rag.yaml), collection `docs`, and [`examples/service/.any-rag/config.yaml`](../../examples/service/.any-rag/config.yaml) is the same config with comments):

```sh
docker compose up -d
curl -sf --retry 30 --retry-delay 1 --retry-connrefused --retry-all-errors http://127.0.0.1:8080/readyz
```

With the profile `postgres` the stack also runs a pgvector Postgres and any-rag uses it:

```sh
ANY_RAG_DATABASE__DRIVER=postgres \
ANY_RAG_DATABASE__URL='postgres://postgres@postgres:5432/anyrag?sslmode=disable' \
docker compose --profile postgres up -d
```

`ANY_RAG_IMAGE` selects another image and `ANY_RAG_PORT` another host port (published on loopback only). The Postgres service uses trust authentication (no password) and publishes no port: this is for local development only and must not be used in production. The default image tag `latest` is published by each release; set `ANY_RAG_IMAGE` to an `X.Y.Z` tag (or a local build) to pin a version.

Metrics are at `http://127.0.0.1:8080/metrics` ([Monitoring](../guides/operations.md#monitoring)). Add documents through the API or a [remote client](remote-client.md) pointed at `http://127.0.0.1:8080`. `check:compose` checks `/readyz`, one ingest and search, on SQLite and on the postgres profile.

The web UI of the server lists its collections (here those of a small demo shop):

![Web UI: the list of collections of the demo shop](../images/collections.png)

With plain Docker, using the [MCP over HTTP example config](../../examples/mcp-http/.any-rag/config.yaml):

```sh image
docker run -d --rm --name any-rag -p 127.0.0.1:8080:8080 \
  -v "$PWD/examples/mcp-http/.any-rag/config.yaml:/etc/any-rag.yaml:ro" \
  ghcr.io/szymonrychu/any-rag:latest \
  serve --config /etc/any-rag.yaml --listen 0.0.0.0:8080 --insecure
curl -sf --retry 30 --retry-delay 1 --retry-connrefused --retry-all-errors http://127.0.0.1:8080/readyz
```

`docker stop any-rag` stops it.

Both compose and the Docker command run with `--insecure`, so there is no authentication; that is acceptable only because the port is published on loopback. For anything shared, set `auth.oidc.issuer` and `server.public_url` instead ([OIDC guide](../guides/oidc-and-access.md)) and put TLS in front. Then use the [remote client](remote-client.md) against it.

Next: [step 5, a laptop and a server in step](../guides/sync.md).
