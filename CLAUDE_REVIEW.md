# Tianshi integration review

Review branch **review/tianshi-integration** against **main** at 0edfb78. The branch includes the earlier collector and documentation. The old directory-search demo branch is unrelated. Review the diff and the original behaviour before proposing changes. Use synthetic data only. Do not contact live systems, deploy, publish secrets or merge.

## Start here

1. Read [the project handover](HANDOVER.md), [sandbox checks](REVIEW.md) and [role guide](deploy/README.md).
2. Inspect the new Go command, migration and public projection first. Then review UI and accessibility against Tianshi-Groups.html. Its combined demo and simulated values must never be served.
3. For each finding, give severity, file and function, expected behaviour, observed behaviour, a safe regression test and a suggested correction. Identify untested assumptions explicitly.

## Paths to follow

| Path | Review questions |
| --- | --- |
| probes.go → monitoring.go → pipeline.go | Can a dashboard edit alter a destination? Does address pinning preserve HTTPS validation? Are redirects, timeouts, cancellations, oversized input and late callbacks handled correctly? Does the private file stay separate from the public directory? |
| store/postgres.go → store/history.go → store/alerts.go | Verify migration and privileges with separate roles. Check event ordering, deduplication, maintenance, concurrent claims, crashes, retries, old IDs and data growth. Validate SQL against PostgreSQL 17. |
| publish.go → public.go → frontend/status.tsx | Inspect missing and stale readings, opt-in history, partial days, public images, hidden groups and service-scoped events. Confirm public output contains no internal service IDs, targets, credentials or raw errors. |
| access/gate.go → store/editor.go → frontend/management.tsx | Verify identity, source checks, origin, CSRF, revision conflicts, approval and audit. Test all group operations through direct API changes and the UI. Ensure image exceptions do not loosen unrelated limits. |
| store/wallpaper.go → frontend/shared.tsx | Check decoded dimensions, re-encoding, metadata, size limits, content policy, separate themes, custom image removal and fallback. |
| cmd/tianshi/main.go → deploy/ | Verify the actual command, role settings, template plus drop-ins, service permissions, proxy TLS, shutdown, migrations and rollback. Templates alone do not enforce the required network policy. |

## Decisions to challenge

- Public approval is a same-editor confirmation on the submitted revision. It is not two-person review. Existing stored public content needs review before import. Audit rows currently identify actor and revision with a generic action.
- The monitor has no PostgreSQL connection. An independent publisher ingests a bounded file. There is no durable worker journal. Long outages can create gaps.
- History is public only when explicitly selected. Enabling sharing includes past observations for that ID. Do not reuse IDs. Daily ratios measure sampled success, including maintenance. They do not measure elapsed availability.
- The notification adapter is a generic authenticated HTTPS webhook. It proposes a narrow outbox-only database role. Validate that grant before use. Delivery is retryable and may repeat. Exhausted rows require operator review.
- Images use a bounded JPEG inside the config document. Check bandwidth, access isolation and the 4 MiB document ceiling. The public page includes the selected public image in its feed.
- The private command requires a dedicated proxy client CA. The public command currently expects a same-host proxy. Confirm topology and compatibility before any rollout. No real endpoints or credentials are provided.

## Verification record

Local checks covered Git whitespace, shell and Python syntax, TSX parsing/transformation, selected JavaScript data-reader fixtures and unit syntax using a substitute executable. The VM operator reported a successful Go build and vet with VCS stamping disabled, race tests, ten collector runs, TestPostgres, frontend type checking and build, nine browser layout checks and both preview widths on the integration sources. TestBrowserStore completed the Python scenario but the final Go assertion expected six writes after three group actions were added. The updated assertion expects nine and checks group membership. The VM operator reran TestBrowserStore with the race detector at 19d85a6. It passed in 24.89 seconds. Loopback TLS certificate warnings appeared during the test. The browser fixture ignores HTTPS errors, so this does not verify live TLS. Live integration, service startup and deployment remain unverified.

On the Dev VM use a separate unprivileged worktree. Record the exact SHA with git rev-parse HEAD. Run bash deploy/check-sandbox.sh. Compare failures with the baseline, format the Go changes, inspect the diff and repeat the tests. The script does not exercise live services or replace the manual checks above.
