# Tianshi frontend handover

The approved Tianshi-Groups.html prototype is a design reference only. Never serve it in production. It combines privileged and public screens. The React and TypeScript implementation uses separate entry points and plain CSS.

See the [project roadmap](../HANDOVER.md) and [sandbox checks](../REVIEW.md) before resuming work.

## Reproduce

From frontend/ run npm ci --ignore-scripts, then npm run build. Run python test_build.py in a Playwright environment with Chromium. From the repository root run go test ./... and the existing preview test. Keep package-lock.json. Do not commit node_modules or dist.

## Contracts

- dist/status consumes GET /status.json every 30 seconds. Supply PublicHandler with the status directory only and an immutable snapshot from BuildFeed via PublishFile. No request should trigger probes. Choose a publisher interval comfortably below 120 seconds. Coordinate clocks and test late snapshots.
- dist/home expects GET /api/directory returning a HomeData object with Groups, Theme and Widgets, plus optional Weather and Cluster readings. Groups contains {name, links:[{name, description, url}]} entries. The React reader also accepts the earlier array format. Only return entries approved for Home. Enforce source restrictions before serving HTML and data.
- dist/management loads GET /api/manage/config, including X-CSRF-Token in the response headers. A save posts one typed change with the current revision and CSRF header. PrivateHandler connects both compiled private views to the gate and store. There is no public management route.

## Editor checks

With compiled assets present, run go test -race -v ./access -args -pgbin /path/to/postgresql/bin -browserpython /path/to/playwright/python from the repository root. This uses a disposable, socket-only PostgreSQL cluster, a loopback TLS server and a test-only identity. The separate OIDC test uses a local signing key. Run the store integration tests separately as documented in store/README.md.

## Remaining work

This is a sandbox implementation. No production service or real OIDC client is configured. The editor stores page preferences, widgets, group visibility, services and UTC events. Home and Management consume independent themes. Status reads only the generated feed. Appearance supports solid colours, the built-in lake and bounded JPEG uploads. Custom images are re-encoded server-side and stored in the theme. Only the Status image is intentionally published. Test both group editors, explicit public confirmation and opt-in history before release. Validate the real proxy paths and least-privilege grants independently.

## Runtime wiring

Use StartPrivate with a cancellable service context to run widget polling. The weather widget sends the configured city to Open-Meteo and selects its first result. Polling is shared, with a five-minute weather interval and a one-minute cluster interval. An absent operator-supplied ClusterSource gives an unavailable reading. Keep endpoint, CA and credential out of the web configuration. Tests use synthetic data.

The publisher command calls Ingest every 30 seconds for history, alerts and atomic publication. RunPublisher remains a simpler callback-only helper. Supply an immutable copy of results keyed by service ID. With nil results checks stay unknown. Use a dedicated, group-inheriting snapshot directory. Mount it read-only for the public process and use StatusFromFiles with the separate public build. Files use mode 0640. No shared access to the project root or PostgreSQL. Monitor publisher errors. Verify the [sandbox templates](../deploy/README.md) before deployment.

Status group names, display names, global notices and notices for visible services are deliberately public. Treat event text as publishable content. Never type confidential information in those fields. The projection limits fields and cannot classify sensitive free text.
