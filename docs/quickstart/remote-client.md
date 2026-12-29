# Quickstart: remote client

With `remote.url` set, the data commands (ingest, search, get, delete, collections, jobs, export, import, whoami), `any-rag mcp` and `any-rag ui` talk to that instance instead of a local database; without it they use the local database. `push` and `pull` always work on the local database and exchange changes with the remote (`--remote`, default `remote.url`). `serve` ignores `remote.url` and always uses its own database. The remote decides tenant and groups from your token; nothing in the client config can widen access.

Start from [`examples/remote-client/.any-rag/config.yaml`](../../examples/remote-client/.any-rag/config.yaml) (replace the example.com hosts):

```sh
cd examples/remote-client
any-rag config validate
any-rag login              # device flow; --browser for a loopback redirect
any-rag whoami
any-rag search "release notes" --collection notes
```

In CI skip `login` and export `ANY_RAG_REMOTE__TOKEN`. Plain `http://` is accepted only for loopback hosts, because it would send the token in clear.

The same commands against a server on loopback (the [MCP over HTTP](mcp-http.md) example, no auth), with `remote.url` overridden from the environment:

```sh ci
(cd examples/mcp-http && any-rag models pull && any-rag ingest ../local-cli/notes --collection notes)
(cd examples/mcp-http && exec any-rag serve 2>/dev/null) &
server=$!
curl -sf --retry 30 --retry-delay 1 --retry-connrefused http://127.0.0.1:7878/readyz
cd examples/remote-client
export ANY_RAG_REMOTE__URL=http://127.0.0.1:7878
any-rag config validate
any-rag whoami
any-rag search "how are hits cited" --collection notes
kill "$server"
```

Sync a local collection with the remote (the remote wins on pull). The remote client config has no local database or collections, so run this from the folder that has them, here [step 1](local-cli.md), and add the remote's address and login with `ANY_RAG_CONFIG`:

```sh
cd examples/local-cli
export ANY_RAG_CONFIG=../remote-client/.any-rag/config.yaml
any-rag push --collection notes --dry-run
any-rag push --collection notes
any-rag pull --collection notes
```

The cached login is used per request, not once per process: when the access token (Keycloak issues one that lasts a minute) has less than 30 seconds left, the client refreshes it from the refresh token, so a long command, `any-rag ui` or `mcp` keeps working for as long as the identity provider keeps the session. Processes share the cache under a lock file next to it (`tokens.json.lock`), so each refresh token is used once even when several run at the same time. A request answered with 401 is repeated once with a newer token when its body can be replayed. The login ends only when the identity provider refuses the refresh (`invalid_grant`, for example after its idle time): then every call says `login required: run 'any-rag login'`, and the next call after a new `login` works without a restart. `any-rag logout` revokes the refresh token at the identity provider (a warning on stderr if that fails) and deletes it from the cache. A cached token is never sent over cleartext http to a host that is not loopback.

CI runs push and pull against a loopback server in the [sync guide](../guides/sync.md).
