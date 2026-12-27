# Quickstart: link documents

Builds on: [step 1](local-cli.md)

New here: a typed link from one document to another, which search can follow.

A link says how two documents relate: `relates_to` (the default), `builds_on`, `derived_from`, `contradicts`, `supersedes` or `see_also`. Both documents must already exist. Run it from the repository root; it uses the database of step 1:

```sh ci
cd examples/local-cli
any-rag link notes/sync.md notes/hello.md --relation builds_on
any-rag links notes/hello.md
any-rag graph
```

`links` lists the links of a document in both directions, and `graph` the most linked documents. `search` also uses links by default: the `graph` method adds the neighbours of the top hits (see [concepts](../concepts.md)). `any-rag unlink` with the same two documents and relation removes a link. Agents do the same with the MCP tools `link`, `links`, `unlink` and `graph`.

On a small demo shop: link its pages, list the links of one and show the graph.

![Terminal: four any-rag link commands between help and handbook pages](../images/cli-link.svg)

```text
$ any-rag link help/returns.md help/shipping.md
any-rag link help/payments.md help/returns.md --relation see_also
any-rag link handbook/packing.md help/returns.md --relation builds_on
any-rag link handbook/support.md help/shipping.md --relation builds_on
linked help/returns.md -[relates_to]-> help/shipping.md	
linked help/payments.md -[see_also]-> help/returns.md	
linked handbook/packing.md -[builds_on]-> help/returns.md	
linked handbook/support.md -[builds_on]-> help/shipping.md
```

![Terminal: the links of help/returns.md in both directions](../images/cli-links.svg)

```text
$ any-rag links help/returns.md
handbook/packing.md -[builds_on]-> help/returns.md	manual
help/payments.md -[see_also]-> help/returns.md	manual
help/returns.md -[relates_to]-> help/shipping.md	manual
```

![Terminal: the graph of the most linked documents](../images/cli-graph.svg)

```text
$ any-rag graph
3	help/returns.md
2	help/shipping.md
1	handbook/packing.md
1	handbook/support.md
1	help/payments.md
handbook/packing.md -[builds_on]-> help/returns.md	manual
handbook/support.md -[builds_on]-> help/shipping.md	manual
help/payments.md -[see_also]-> help/returns.md	manual
help/returns.md -[relates_to]-> help/shipping.md	manual
```

Next: [step 4, run it as a service](service.md).
