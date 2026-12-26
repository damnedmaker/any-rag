# Quickstart: MCP over stdio

Builds on: [step 1](local-cli.md)

New here: an agent searches your notes over MCP, with no shell commands of its own.

MCP (Model Context Protocol) is how a coding agent calls tools. `any-rag mcp` serves the tools `search`, `get_document`, `get_chunk`, `list_collections`, `ingest`, `delete_document`, `job_status`, `set_meta`, `find_by_meta`, `link`, `unlink`, `links` and `graph` on stdin and stdout, for a local MCP client. Stdout carries only protocol frames; logs go to stderr.

This example has its own folder and config, so it prepares its own database with the same notes:

```sh ci
cd examples/mcp-stdio
any-rag models pull
any-rag config validate
any-rag ingest ../local-cli/notes --collection notes
```

Speak the protocol by hand: initialize, then call `search`. The server answers every request it read before stdin closes, then exits.

```sh ci
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"quickstart","version":"0"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search","arguments":{"query":"how are hits cited","collections":["notes"]}}}' |
  any-rag mcp 2>/dev/null | grep '"structuredContent":{"hits":\[{.*"path":"hello.md"'
```

To use it from an MCP client, register the server as in [`examples/mcp-stdio/mcp.json`](../../examples/mcp-stdio/mcp.json) (set the absolute config path). With `remote.url` set, the same command proxies every tool call to the remote; see [remote client](remote-client.md).

Next: [step 3, linked documents](links.md).
