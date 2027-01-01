# Configuration store

Go 1.27 or newer. Run go test ./... for unit tests. Run go test -race -v ./store -args -pgbin /usr/lib/postgresql/17/bin as an unprivileged user for a disposable database. The test starts its own cluster in a private temporary directory with no TCP listeners. It does not import data or connect to a pre-existing server.

## Production integration still required

Use a dedicated local PostgreSQL database. Configure listen_addresses = '' and local peer authentication with explicit role mappings. Restrict socket directory access. Open accepts only an absolute Unix socket directory and connects to .s.PGSQL.5432. The dialer refuses TCP and alternate addresses. Validate the server configuration separately.

Run Store.Migrate with a schema owner in a one-shot service before starting the application. Close that pool. Do not grant the runtime role ownership, schema creation, role administration or permission to modify audit history. For a dedicated database and pre-provisioned role tianshi_app, an example of the minimum application grants follows.

```sql
GRANT SELECT ON tianshi.observations TO tianshi_app;
GRANT SELECT (attempts) ON tianshi.outbox TO tianshi_app;
GRANT USAGE ON SCHEMA tianshi TO tianshi_app;
GRANT SELECT, UPDATE (revision, document) ON tianshi.config TO tianshi_app;
GRANT INSERT (revision, actor, action) ON tianshi.audit TO tianshi_app;
```

Open the runtime pool under the restricted role. Wire http.HandlerFunc(db.Directory) and http.HandlerFunc(db.Inventory) into access.Routes through access.New. Never mount either on the public status listener.

## Data model

A revisioned JSONB document keeps ordered groups, services, display preferences and event definitions together. This first version is for small installations, with a 4 MiB limit. Themes can include a bounded, server-reencoded JPEG. Observations, alert state and pending deliveries live in separate schema v2 tables. No monitor credentials or session tokens belong in the configuration. See [the runtime guide](../deploy/README.md) for role grants and retention.

Save compares the expected revision and inserts an audit row in the same transaction. The caller must take actor from the verified session. The audit row records revision, actor, timestamp and action only. It is not a full diff or an off-host audit log. Back up the database independently.

PrivateHandler wires the store into the IP and session gate. Only POST /api/manage/config accepts changes. Each change includes a revision, kind, ID and typed value. The gate supplies the actor. A 409 requires a fresh read before retrying. Public changes require an explicit Approved flag. Review previously published text before import. Least-privilege testing and backup restoration are still needed before deployment. Keep credentials out of the document. Page checks store private address pins and network allocations here. Only administrators and the owning page’s editors may read them. The worker independently enforces its installation rules.
