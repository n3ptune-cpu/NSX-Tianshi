# Tianshi development handover

**Resume with the monitoring collector review.** Work in an isolated development environment. The repository has library code and browser builds, but no complete production startup or migration procedure.

## Checkpoints

| Source | What it establishes |
| --- | --- |
| [Application checkpoint 0edfb78](https://github.com/n3ptune-cpu/NSX-Tianshi/commit/0edfb78ded74faebaca5b0855279e55545b95a5a) | Baseline on main at the time of this review. Includes the editor, access layer, database, widgets and status publishing. |
| [Collector 02b927f](https://github.com/n3ptune-cpu/NSX-Tianshi/commit/02b927fb7399a112ee8f5db54309bdbdfceeedd7) | Separate branch `review/monitoring-collector`. Two Go files only. Compilation, race tests and integration are outstanding. |
| `review/directory-search` | Experimental changes to the old preview. No dependency on this branch for application development. |

The earlier sandbox handover reports browser tests at three widths, a disposable PostgreSQL 17 cluster, a simulated HTTPS identity provider and Go race tests. Those results predate the collector. No live identity provider, proxy, firewall or deployment verification is recorded here.

## What to do when sandbox access returns

1. Inspect the existing checkout before pulling. Record `git status --short --branch`, `git log -1 --oneline` and `git diff --stat`. Check staged and untracked work too. Preserve local changes privately. The original source was uploaded as a snapshot, so the VM may have different history.
2. Compare the sandbox against the application checkpoint in a separate checkout. Reconcile missing source or tests individually. Exclude credentials, environment files, deployment data, logs and build output. Never overwrite the original working tree to resolve a mismatch.
3. Run the [baseline checks](REVIEW.md) on main. Repeat on the collector branch in a separate worktree. Record commit IDs, tool versions, actual passes, skips and failures. Separate pre-existing failures from new regressions.
4. Review the collector and complete milestone 1 below before connecting any network checks. Keep release changes separate from development.

## Where the application lives

| Area | Implemented in source | Still open |
| --- | --- | --- |
| Home | [Directory](frontend/home.tsx), search, groups, compact mode, page theme and [widgets](widgets.go) | Compare layout and interactions to the approved reference. Test unavailable and stale providers. |
| Management | [Editor](frontend/management.tsx), [typed changes](store/editor.go), group visibility, services, UTC events, themes and widgets | Group ordering, membership workflow, safe deletion and publication review |
| Private access | [Gate and OIDC](access/README.md), source restrictions, approved accounts, session and CSRF checks | Real issuer and proxy verification, session restart behaviour in the deployed topology |
| Storage | [PostgreSQL](store/README.md), revisioned configuration, transactional audit records | Restricted runtime grants, history schema, retention and restore rehearsal |
| Public status | [Projection and atomic publisher](publish.go), [read-only handler](public.go), [reader](frontend/status.tsx), events and expiry | Reviewed public text, measured history, service startup and read-only mounts |
| Monitoring and alerts | Collector branch only, with injected check functions | Actual probes, private results transport, persistence, alert delivery and supervision |

## Design and trust boundaries

Use [Tianshi-Groups.html](Tianshi-Groups.html) for the approved Home, Status and Management interactions. Its combined screens and simulated metrics are design examples. Keep the three React builds separate. The current build uses TypeScript and plain CSS. Tailwind appeared in the initial plan and is not installed.

Target one unprivileged Debian guest with native systemd services. Reuse an existing guest only after review and backup. Run core, monitoring, publishing, public serving and notifications with separate permissions. Keep the worker movable to a separate guest if outbound restrictions cannot be enforced.

- Home requires an approved source. Management additionally requires explicit issuer and subject approval through Pocket ID. Keep authentication in the application. No default administrator or fallback password.
- PostgreSQL uses local Unix sockets and peer authentication only. Separate migration ownership from runtime permissions. Keep the monitor and public process away from the database.
- The private publisher needs configuration and readings. Decide how it receives the minimum data before assigning service permissions. The current Go callback is in-process. Separate processes need a restricted local interface.
- The public listener receives only the status build and read-only generated snapshot. No management routes, credentials, private assets or request-triggered checks.
- Review proxy, guest firewall, same-bridge traffic, IPv4, IPv6 and tailnet permissions independently. Keep real topology, addresses and incident details private.

## Remaining milestones

### 1. Validate the collector and connect approved checks

- [ ] Run formatting, unit and race checks on the collector branch. Exercise simultaneous readers, multiple services, duplicate starts, cancellation and restart. A callback that ignores cancellation can block shutdown.
- [ ] Agree interval, timeout, failure threshold and retention limits. Current behaviour is immediate first check, degraded before the threshold, down at threshold and up on the next success. History is bounded in memory and disappears on restart.
- [ ] Add an operator-controlled registry keyed by service ID. Editing a directory URL must never grant probe access. Define allowed destinations, protocols, ports, redirect handling and address validation. Exercise approved and rejected cases with local fixtures only.
- [ ] Distinguish a failed service from a missing worker or invalid configuration. Verify the explicit Unknown outcome and size the concurrency limit under load.
- [ ] Demonstrate the path from synthetic check through Collector.Readings, BuildFeed and StatusFromFiles to the browser. Confirm missing, late and future readings become unknown. Stop publishing and verify the whole feed expires after 120 seconds. Check that internal IDs and diagnostics stay private.

#### Collector review checkpoint

The callback now returns Healthy, Failed or Unknown. Unknown clears consecutive failures. Shutdown and restart clear the displayed state while retaining history on the same collector instance. No shutdown sample is added. The default cap is eight concurrent callbacks. RunLimited accepts a positive override. One scheduling goroutine still exists per approved service. A callback must honour cancellation.

Added tests for startup, cancellation, capacity, restart, unknown results and BuildFeed privacy and freshness. These tests use synthetic functions only. No live probes or process startup are wired. The local diff check passed. The editing host lacks the Go toolchain, so formatting, compilation and race checks remain pending.

Next, check out the collector commit above in an isolated Go 1.27 sandbox. Run the following from the repository root before implementing a network adapter.

```sh
go fmt ./...
git diff --check
go test -race -count=10 -run '^TestCollector' .
go test -race ./...
```

Record failures and skipped integration tests separately. Follow [the sandbox checklist](REVIEW.md) from the documentation branch for the full suite.

### 2. Store measurements and build the status history

- [ ] Keep observations outside the revisioned configuration document. Design a migration, indexes, retention, deduplication and a restricted write path. Test restart, delayed samples, database outages and rollback.
- [ ] Define how gaps, maintenance, degraded states and partial windows affect uptime. Test known sample sequences before displaying a percentage. Show insufficient data explicitly.
- [ ] Replace simulated history bars with reviewed aggregates. Test hidden groups, unpublished services and stale data across all time ranges. Never publish raw diagnostics.

### 3. Deliver notifications

- [ ] Choose providers and recipients privately. Define outage and recovery transitions, maintenance suppression, deduplication, bounded retries and restart behaviour.
- [ ] Test with a fake receiver. Verify one alert per transition, no duplicate storms after restart and no credentials in logs or payloads. Keep delivery failures independent of monitoring.

### 4. Finish the editor and public content controls

- [ ] Add move up/down and membership actions for both group types. Preserve stable IDs, ordering and visibility after reload. Reject stale revisions and audit each change.
- [ ] Prevent deletion of populated or final required groups. Validate references on the server and test concurrent edits.
- [ ] Review public labels, group names and event text. Require explicit approval and invalidate approval when reviewed content changes. Test direct API writes as well as the UI. Existing validation and a publication flag alone do not demonstrate this workflow.
- [ ] Compare all three builds with the reference at mobile and desktop widths. Check keyboard navigation, loading, empty and unavailable states. Document remaining differences. Keep custom uploads disabled until file validation, storage isolation and deletion are designed.

### 5. Prepare a controlled release

- [ ] Add executable entry points, configuration validation, service supervision, restricted filesystem access and shutdown handling. Document startup dependencies and failure behaviour.
- [ ] Complete the [release checks](REVIEW.md). Rehearse backup and restoration, test in parallel with the existing services and arrange independent review before cutover.

## End-of-session record

Update this file with the exact branch and commit, changed behaviour, checks run and skipped, unresolved decisions and the next reproducible action. Record whether changes reached GitHub, the sandbox or a deployment separately. Keep raw test output and operational evidence private.
