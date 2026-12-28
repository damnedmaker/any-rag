# any-rag documentation

## The path

Read in this order. Each step adds one idea to an earlier one.

1. [Index and search one folder on a laptop](quickstart/local-cli.md)
2. [Let an agent use it over MCP](quickstart/mcp-stdio.md)
3. [Link documents](quickstart/links.md)
4. [Run it as a service](quickstart/service.md)
5. [Keep a laptop and a server in step](guides/sync.md)
6. [Logins and tenants](guides/oidc-and-access.md)
7. [Kubernetes](running/kubernetes.md)

![Search with hits in the web UI](images/search.png)

## Further

Ideas and limits:

- [Concepts](concepts.md)
- [Access and tenants](access.md)
- [Limits](limits.md)

Guides and more quickstarts:

- [Agents](guides/agents.md)
- [MCP over HTTP](quickstart/mcp-http.md)
- [Remote client](quickstart/remote-client.md)
- [Embedders](guides/embedders.md)
- [Multitenancy](guides/multitenancy.md)
- [Receiving any-sdd specs](guides/any-sdd.md)
- [Operations](guides/operations.md)
- [Admin backup](guides/admin-backup.md)
- [Migration: upgrades, and local to shared](guides/migration.md)
- [Ways to run it](running/README.md)

Examples:

- [Local CLI](../examples/local-cli), [MCP over stdio](../examples/mcp-stdio), [MCP over HTTP](../examples/mcp-http), [remote client](../examples/remote-client), [sync](../examples/sync), [service](../examples/service), [OIDC](../examples/oidc), [web UI](../examples/web-ui), [Kubernetes](../examples/kubernetes)

Reference:

- [Configuration](reference/config.md) and its [JSON schema](reference/config.schema.json)
- [CLI](reference/cli/any-rag.md)
- [HTTP API (OpenAPI)](reference/openapi.yaml)
