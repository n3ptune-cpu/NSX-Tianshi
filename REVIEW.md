# Sandbox verification and release checklist

See [HANDOVER.md](HANDOVER.md) for branch scope and implementation order. Use synthetic fixtures in an isolated sandbox. Do not contact live infrastructure during repository tests. These checks are regression evidence, not an independent security audit.

## 1. Check prerequisites

Run from the repository root as an unprivileged user. Use Go 1.27 or newer with race detector support, Node.js and npm, Python 3 with Playwright, Chromium and disposable PostgreSQL 17 binaries. The browser tests use the chromium executable on PATH. Check that the executable actually starts.

```sh
git status --short --branch
git rev-parse HEAD
go version
node --version
npm --version
python3 -c 'from playwright.sync_api import sync_playwright'
chromium --version
PGBIN=/usr/lib/postgresql/17/bin
"$PGBIN/postgres" --version
"$PGBIN/initdb" --version
```

Adjust PGBIN to the sandbox binary directory. Keep it set in the same shell for step 3. No running PostgreSQL server or live credentials are required.

## 2. Build and run the baseline

```sh
(cd frontend && npm ci --ignore-scripts && npm run build)
python3 frontend/test_build.py
python3 test_preview.py
go test -count=1 -v ./...
go test -count=1 -race ./...
git diff --check
```

Stop and investigate failures before relying on later results. The frontend build type-checks and bundles three entry points. Confirm the status bundle has no private application routes. The browser suite covers Home, Management and Status at 360, 1280 and 1920 pixels. The standalone preview test covers only the older demo.

On a development branch with Go edits, run `go fmt ./...` and inspect the diff before repeating the tests. Keep dependency lockfiles under review. Exclude installed packages and build output from commits.

## 3. Run the tests that skip without explicit arguments

```sh
go test -count=1 -race -v ./store -run '^TestPostgres$' -args -pgbin "$PGBIN"
go test -count=1 -race -v ./access -run '^TestBrowserStore$' -args -pgbin "$PGBIN" -browserpython "$(command -v python3)"
go test -count=1 -race -v . -run '^TestPipelineRecovery$' -args -pgbin "$PGBIN"
```

Require an explicit PASS for each named test. A successful package result can include skipped tests. The browser test requires the compiled assets from step 2. It drives the editor with a test identity and temporary database. The OIDC tests use a simulated issuer. Live Pocket ID, TLS termination and real proxy behaviour remain separate deployment checks.

TestPipelineRecovery requires the compiled Status assets. It drives synthetic measurement rounds for 167 and 256 services, stops and restarts its own PostgreSQL cluster, replays the handoff and checks the public HTTP response and queued transitions. It checks all ten missed rounds, then verifies delivery order. A full 120-reading fixture includes an incident and recovery early in a simulated ten-minute database outage, followed by unknown readings after control expiry. The test measures ingestion separately from notification delivery. The test also removes the worker handoff and verifies unknown status followed by recovery. TestRegistryCapacity separately exercises scheduling and timeout limits.

## 4. Review failure cases

| Area | Expected evidence |
| --- | --- |
| Public routing | Only expected static assets and status JSON are available. Private paths, unknown files, writes and missing snapshots fail closed. |
| Publication | Inspect both snapshot.go and the active BuildFeed path in publish.go. Exclude hidden rows, private destinations, diagnostics, unapproved text and internal identifiers. A changed label must lose its approval. |
| Freshness | Test stale measurements separately from a stopped publisher. Missing, future and expired observations must never look healthy. Test the browser with a previously healthy feed after publishing stops. |
| Private access | Test unapproved sources and subjects, incorrect issuer and audience, replay, expired sessions, forged forwarding headers, logout and dependency outages. |
| Editing | Exercise origin and CSRF checks, creation, reload, conflicting revisions, invalid references, transaction rollback and audit records. |
| Monitoring | Use synthetic check functions. Confirm threshold transitions, cancellation, bounded memory, immutable copies, no overlap per service and unknown status when data stops. |
| UI | Check narrow layouts, focus order, search with no results and long text. Distinguish simulated values in the reference from actual readings. |

Record each finding with severity, affected file, failing test or reproduction steps, expected result and proposed fix. Mark missing coverage as open. Never weaken a test to obtain a pass.

## 5. Before any production migration

Begin isolated staging with the [independent warning and recovery drill](deploy/README.md#first-staging-gate--independent-warning-and-recovery). Record receipt of the actual messages before enabling integrations. A checker exit code alone is insufficient.

These are future operator checks. Keep deployment evidence in a private location.

- [ ] Verify guest identity, unprivileged mode, nesting, mounts, listeners, existing credentials and effective network permissions. Back up the existing service and rehearse restoring it separately.
- [ ] Verify socket-only PostgreSQL, peer mappings, migration and runtime grants, audit protection and backup restoration. Follow [store guidance](store/README.md).
- [ ] Check the trusted proxy chain, source restrictions, canonical host, TLS and approved issuer and subjects against [access guidance](access/README.md). Confirm the public process cannot access the private build or database.
- [ ] Test approved worker destinations and default denial across all network paths. Verify local account permissions independently of guest-level policy.
- [ ] Simulate a stopped worker, stopped publisher, database outage, identity provider outage and failed notification provider. Document alarms, user-visible behaviour and recovery.
- [ ] Record the previous working build, configuration, schema version and backup. Rehearse switching back in isolation. Check migration compatibility before rolling back binaries.
- [ ] Inject known synthetic failures and recoveries, compare notification timestamps with an independent canary on another host, resolve findings and obtain production approval. Keep the retired Kuma instance offline.

If access boundaries fail, private data is exposed or status becomes unreliable, stop the trial. Restore the previous routing and service configuration using the rehearsed procedure. Preserve evidence privately and reconcile any writes before restoring database state.
