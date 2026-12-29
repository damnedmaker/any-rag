# Access and tenants

For architects: who can read and change what, where that is decided, and what is not protected. The steps to set it up are in [OIDC and access](guides/oidc-and-access.md) and [multitenancy](guides/multitenancy.md); every key is in the [configuration reference](reference/config.md).

```mermaid
flowchart LR
  C[Caller] -->|bearer token| V[Verify token]
  V --> T[Pick one tenant]
  T --> R[Match groups with rules]
  R --> D[(Documents of that tenant)]
```

## Who is calling

any-rag issues no accounts and no tokens. With `auth.oidc.issuer` set, each API and MCP request needs a bearer token of your identity provider: signed with an asymmetric algorithm, from that issuer, for `auth.oidc.audience`, not expired, with a subject and with the claim `typ` equal to `Bearer`, unless `auth.oidc.token_type_check` is `none` (see [providers without `typ`](guides/oidc-and-access.md#providers-without-typ-such-as-dex)). Keycloak sets that claim; with the default check, a provider whose access tokens lack it is rejected. Groups come from a claim of the same token.

Without an issuer there is no login: every caller is the one local principal (`local.principal`). By default it holds the group `*`, which reads everything in its tenant, may create and delete collections, and may write wherever a rule matches. `serve` then refuses a listen address beyond loopback unless you pass `--insecure`.

The local CLI opens the database itself. Whoever can run it against that database can name any tenant.

## Which tenant

A request works in exactly one tenant. Its source is one of:

- a claim of the token (`auth.claims.tenant`). If the claim is absent, or none is configured, the caller lands in `tenancy.default_tenant`, unless `tenancy.require_claim` rejects a missing claim;
- a list in the config (`tenancy.tenants`) that grants tenants to groups. `tenancy.feed` can add tenants to that list at runtime, from a feed read over HTTP. Every group in `tenancy.feed.groups` may enter all of those, under the global access rules.

Collections, documents, links, jobs and the sync feed belong to a tenant, and queries filter on it. In a service all tenants share one database; the separation is done by any-rag, not by row security of Postgres. Run separate instances with separate databases when that is not enough.

## What a member may do

Access rules match a collection and a path. The first matching rule wins and names two group lists:

| Right | Needs |
|---|---|
| See a document in search, get, links and sync | a `read` group of its rule |
| Write or delete it | a `write` group of its rule; this does not include reading |
| Set its meta, link from it or unlink | a `write` and a `read` group; linking also needs `read` on the target |
| Create and delete collections | a group in `access.admins` |
| Everything in the tenant, rules or not | a group in `access.admins` |

A document that no rule matches is hidden from everyone but admins. The groups are stamped on each document when it is written. After a rule change a background job stamps again, and the old groups apply until it finishes. A tenant with its own `access` block uses that block in place of the global one.

A [full backup](guides/admin-backup.md) holds every tenant. It is a local command only, with no HTTP endpoint.

## Rule changes

`any-rag serve` with the `worker` role queues the stamping job for every tenant in the database, also those that come from a token claim: when it starts and then every minute. Until the job is done, the old groups apply. `any-rag jobs list` shows the `restamp_acl` job of a tenant.

Every server that uses the same database needs the same `access` and `tenancy.tenants` config, or they stamp each other's documents back and forth. Other commands, `any-rag mcp` and `any-rag ui` included, stamp only `tenancy.default_tenant` and the tenants in `tenancy.tenants`.

## What is not protected

- **Collection names.** Every caller of a tenant can list its collections, also those whose documents it cannot read.
- **Tokens stay valid until they expire.** The server checks a bearer token without asking the provider again, so removing a user from a group takes effect with the next token.
- **Copies.** A peer that pulled a document keeps it after losing access, until a `pull --full` ([sync](guides/sync.md)).
- **Stored content is not encrypted.** Whoever can read the database or a backup reads every tenant in it.
- **External embedders see text.** With an [API embedder](guides/embedders.md), documents and queries are sent to it.
- **Internal meta is not secret.** The web UI hides `internal_meta`; a reader still gets it over the API and MCP.
- **Write without read.** The MCP guard against overwriting a long document reads as the caller, so it does not protect a group that may write but not read.
- **Open endpoints.** `/healthz`, `/readyz`, `/.well-known/oauth-protected-resource` and the paths below it, the web UI's `/auth/login`, `/auth/callback` and `/static/`, and, when metrics are enabled, `/metrics` need no token. Metric labels name no tenant, user or collection.

## Choosing a setup

| Who uses it | Setup |
|---|---|
| One person | local, no issuer |
| One team | a service with an issuer, one tenant, rules by path |
| Teams that must not see each other | `tenancy.tenants`, or a tenant claim with `require_claim` |
