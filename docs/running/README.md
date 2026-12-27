# Running any-rag

One binary, several ways to run it. Each way has one page.

| Mode | Page |
|------|------|
| Local CLI | [step 1](../quickstart/local-cli.md) |
| MCP over stdio | [step 2](../quickstart/mcp-stdio.md) |
| MCP over HTTP | [MCP over HTTP](../quickstart/mcp-http.md) |
| Service: compose, container | [step 4](../quickstart/service.md) |
| Remote client | [remote client](../quickstart/remote-client.md) |
| Kubernetes via the chart | [kubernetes.md](kubernetes.md) |
| Web UI | [web-ui.md](web-ui.md) |

Get the binary first: [install from a release zip](install.md). New here? Follow [the path](../README.md); the keys are in the [configuration reference](../reference/config.md).

CI runs `config validate` on every example (`mise run check:examples`) and the `sh ci` blocks of the quickstarts and the web UI page. Compose and the chart need a container runtime or a cluster: CI checks the compose file against the snapshot image and renders the chart with the values example.

![The collections page of the web UI](../images/collections.png)
