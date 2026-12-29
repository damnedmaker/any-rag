# Guide: migration

Two moves: a newer version of any-rag, and documents written on a laptop going to a shared instance.

## Upgrade to a newer version

What the code does:

- The database migrations are embedded in the binary. Those up to schema 13 cannot be undone (several drop and rebuild tables); later ones can be reverted with `migrate down` ([operations](operations.md#reverting-migrations)).
- Every command that opens the local database applies the pending ones, `serve` and `admin export` included. `any-rag migrate` applies them and exits.
- A binary [refuses a database that a newer one has migrated](operations.md#migrating-ahead-of-startup), so a rollback fails at start until the database is taken down or restored. Releases up to 0.28 have no such check and start on it.

So:

1. Read the [changelog](../../CHANGELOG.md) from your version to the new one.
2. Stop the writers, back up with the version you run now ([backups](operations.md#backups)) and record its schema version (`any-rag migrate` of that version prints it). A new binary migrates the database before it exports, and an [admin backup](admin-backup.md) restores only into a binary of the same schema version.
3. Install the new [release](../running/install.md) or image tag.
4. Start it and check `GET /readyz`.

With the chart, run `helm upgrade` with the new `--version` and your values file. A values file that sets `image.tag`, as the [example](../../examples/kubernetes/values.yaml) does, keeps the old image until you change it. With SQLite the chart stops the old pod before it starts the new one. With Postgres it rolls: the new pod's `migrate` initContainer changes the schema while the old pod still serves, so scale the Deployment to 0 first if that is not acceptable. A pod of the older release that restarts after the new one has migrated a Postgres database is refused until the rollout finishes.

To go back past schema 13, or to keep the data as it was, install the old version and restore the backup taken with it: a `pg_dump` or a SQLite file copy in place of the migrated database (remove leftover `-wal` and `-shm` files), or an admin archive imported into a new, empty database.

## Move from a local database to a shared one

"Shared" is an instance that several people or agents reach ([service](../quickstart/service.md), [Kubernetes](../running/kubernetes.md)). There are two ways.

### Merge your documents into it

Use this when the shared instance already holds data, or others will add their own. Use [`push`](sync.md).

- With SQLite, `--tenant` or `ANY_RAG_TENANT` uses a separate database file per tenant and overrides `database.url`: push with the same flag you wrote with.
- Configure every collection you push on the shared instance first; a push into an unknown one fails with `not found`.
- The tenant and the groups come from your login on the remote, not from your local database. You need write access there.
- A document that exists on both sides with different content is a conflict ([sync](sync.md#push-conflicts-and-pull)).
- Documents, deletions, `meta` and links travel; see [what sync carries](sync.md#links). Embeddings are reused only when the embedding space matches, else the receiver makes them again.
- Jobs, history and the local ids do not travel.

With `auth.oidc` in the local config ([remote client](../quickstart/remote-client.md)):

```sh
ANY_RAG_REMOTE__URL=https://rag.example.com any-rag login
any-rag push --collection notes --remote https://rag.example.com --dry-run
any-rag push --collection notes --remote https://rag.example.com
```

Set `remote.url` for `login` only: left in the local config, it sends `ingest` and `search` to the shared instance too.

### Replace its database with yours

Use this only to seed a new instance from one local database. [`admin export` and `admin import`](admin-backup.md) copy everything, from SQLite to SQLite or Postgres. They do not merge:

- Import needs a database without collections or documents. A server that has started once has its configured collections, so it needs `--replace`, which wipes every tenant.
- Both ends need the same schema version: run the same any-rag release on both.
- With SQLite, export with the same `--tenant` (or `ANY_RAG_TENANT`) you wrote with. Without it you export the default database, and `import --replace` then wipes the shared instance and fills it with the wrong data.
- With SQLite on the server side, import without `--tenant`: with it the data lands in that tenant's own file, not in the database the server reads.
- Rows keep their tenant. Data you wrote locally under the tenant `default` stays under `default`; no command renames a tenant. The shared instance must serve that tenant name to your users ([multitenancy](multitenancy.md)).
