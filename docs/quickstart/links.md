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

Next: [step 4, run it as a service](service.md).
