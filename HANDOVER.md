# Tianshi development handover

## Separate monitor imports from Home · work/tianshi-sites

Management now groups eligible paused imports under Monitors and keeps conversion under Status pages. Home omits hidden import-only groups. Mixed groups remain available for ordinary services. Legacy storage is unchanged until conversion. Never infer ownership from a private group name.

Passed build, four Chromium widths, preview and race-enabled PostgreSQL 17 TestBrowserStore. Skipped the full backend rerun for this frontend change. Next verify page ownership and network policy before conversion.

## Management staging update · work/tianshi-sites

Release 72b8df6 passed the full sandbox and an isolated monitor start, upgrade and rollback rehearsal with synthetic settings. The staging Management assets, core, publisher, monitor and notification roles were updated. Verified served asset bytes, anonymous route restrictions, paused import counts and canary recovery after a transient unknown reading. Home and public Status cutovers remain pending.

No outer rules or page grants were added. Next verify interactive sign-in, review authorized destinations and capacity, and test the shared policy with both roles before converting imports. A full multi-role downgrade and a fresh-guest restore remain untested. Keep backup and deployment details outside Git.

## Shared installation policy · work/tianshi-sites

Core and monitor can consume one optional page-policy credential through role-specific drop-ins. Inline lists remain supported separately. Scope changes inside the outer boundary stay in Management. Coordinate both restarts for outer changes because each process has a separate startup snapshot.

Passed Go formatting, build, tests, vet, race tests for cmd/tianshi and store, and offline systemd unit verification with the built binary. No live systemd activation or full database/browser rerun for this startup-only change. Next rehearse coordinated upgrade and rollback with synthetic credentials before staging. No cutovers.

## Monitor page switcher · work/tianshi-sites

The monitor list offers a switcher when more than one named page is editable. Switching resets filters and local editor state. The switcher locks during edits and Back to pages asks before discarding a monitor draft. Other navigation still needs a broader unsaved-change review.

Verified the frontend build, Chromium at four widths with mixed page roles, directory preview and race-enabled TestBrowserStore on PostgreSQL 17. Skipped the full backend suite for this UI change. No staging or production changes. Next rehearse role upgrades and review network provisioning before moving paused imports.

## Page monitor UI polish · work/tianshi-sites

Page monitors now show recent results, latency, visibility and capacity with search and health filters. Edit contains the confirmed delete action. Editing and duplication preserve default timing. Page settings keep selected shared services visible during search and place network allocation alongside service selection on wide screens.

The frontend build, Chromium checks at 360, 1280, 1920 and 3440 pixels, directory preview and race-enabled TestBrowserStore with PostgreSQL 17 passed. This frontend pass skipped the full backend sandbox and live provider tests. No staging or production changes.

Next rehearse role upgrades and rollback. Review how to provision network limits without routine file edits while preserving the worker boundary. Verify legacy page assignments, protocols and timeouts before moving paused imports.

## Web migration and isolated TCP dispatch · work/tianshi-sites

Management now lets an administrator move eligible paused Kuma placeholders to an imported page under Status pages → Page monitors. The move is revision checked and creates a fresh paused, unlisted check using the page policy. Current private name, interval and failure threshold are preserved. Future scoped imports retain the original page and kind. For legacy data, verify both explicitly against the private review, including any destination corrections. Target addresses, timeouts, old credentials, historical readings and redirect behavior are not imported. Editors can manage converted checks without seeing unrelated import candidates.

Debian verification passed Go formatting, tests, vet, the full sandbox including PostgreSQL 17, mixed permissions and revocation, Chromium, preview and recovery. The separate race-enabled deploy/test-page-dispatch.sh test used two real TCP listeners on isolated loopback. One page stopped after withdrawal while the other completed all three rounds. No live provider, infrastructure or staging change. No non-TCP listener or full-capacity dispatch rehearsal in this milestone.

Next rehearse role upgrades and rollback with synthetic settings. Review installation policy provisioning and imported timeouts before moving real records. The outer policy still needs matching core and worker settings. Older placeholders do not carry the original page or protocol. Keep existing private deployment files outside Git and leave all cutovers pending.

## Dashboard network allocation · work/tianshi-sites

Administrators can divide an installation zone between named pages in Services & address, reserve capacity and grant narrower ranges or individual IPs. Page editors receive their page allocations only. Independently checked worker rules still define the outer boundary. Existing whole-zone assignments stay exclusive. See deploy/README.md. No live changes.

Debian sandbox passed including race checks, PostgreSQL 17, browser session and permissions, recovery, staging importer and previews. The final frontend build and four-width browser suite passed again after scroll and save-flow changes. Set TIANSHI_PREVIEW_DIR to a private native directory to capture synthetic screenshots with frontend/test_build.py. Worker lifecycle tests use simulated time and synthetic probe results after real policy validation. No packets or live providers were used.

Next rehearse actual dispatch with isolated synthetic listeners, including sustained load and revocation. Verify coordinated role compatibility before any staging update. The worker excludes overcommitted zones and existing publisher leases can persist until refresh or expiry. Changes outside installed protocol, port, hostname, path and network rules still require operator settings. The default page and imported static monitors have not been converted. Preserve private worksheet corrections during mapping. No cutovers.

## Page monitor development checkpoint · work/tianshi-sites

Follow-up verification passed Go tests including the worker boundary, PostgreSQL 17 with race detection and the frontend build after separating zone limits from the check payload. Repeat Chromium after the final changes.

Work in progress, no rollout. User requires normal operations in Management without CLI or approval per check. Named status pages now have an editor and admin page-check workflow. The global default and imported shared services remain separate. Core and monitor require matching independent PageRules with Zone, Limit, Kind, Network, Port, Host and Path. No rules means denied. Admin assigns a unique zone in Services & address. Editors manage only within that zone. Still needs dashboard policy provisioning, migration mapping, end-to-end live worker dispatch tests and review of quotas, cleanup, stale control and publication. Existing staging monitors remain paused. Go tests, disposable PostgreSQL 17 and Chromium at four widths passed before quota and clock refinements. Repeat the full sandbox before staging. No live probes or production changes.

## Staging ICMP socket permission · work/tianshi-sites

A dedicated monitor group range was configured in the staging guest and persisted in sysctl.d. Opening an unprivileged IPv4 ping socket succeeded as monitor and failed as core. No packets sent, imported checks still paused. No code change or repeat sandbox run. Confirm after reboot and check authorized reachability, egress denial and thresholds before activation. Reconcile private worksheet overrides before using destination data.

## Offline destination worksheet · work/tianshi-sites

Five synthetic Kuma tests passed including tenant isolation, holds, unsafe host rejection and draft digest checks. No runtime change or full sandbox rerun. Destination fields are outside the approved draft digest. Verify them independently on the inventory host and reconcile IDs before configuring pins. No imported targets activated.

## Staging monitor upgrade · work/tianshi-sites

Only the staging monitor was switched to the checksum-verified b7ab6f0 build. The prior unit override was retained for rollback. A new HTTPS canary observation persisted as up and the feed stayed isolated. Imported checks remained paused, hidden and unpublished with no observations. No source changes or repeat sandbox run for this operational check. Live DNS, ICMP, HTTP policies and destination approvals remain pending. Review the scoped private inventory before activation.

## Paused staging import · work/tianshi-sites

The scoped staging importer validates ownership and keeps new pages disabled and checks private and paused. The full Debian sandbox passed including PostgreSQL 17 import, race, recovery and browser tests. The approved staging import followed encrypted backup verification. Stored isolation and canary continuity were checked. No live destination tests, monitor upgrade or public cutover in this milestone. Next review pinned targets, response policies, timing and held entries privately before scheduling any checks. Verify page listings and delegated access separately.

## Private probe policy support · work/tianshi-sites

Go formatting, tests and full Debian sandbox passed with synthetic A responses, HTTP path and status checks, lease and slot constraints, PostgreSQL 17, Chromium and pipeline replay. No real provider targets tested or activated. Extended checks require explicit worker capacity and cadence review. ICMP retains its fixed timeout. The 90-second freshness boundary can still yield Unknown under slow responses. Next rehearse the scoped staging import and review destinations privately.

## Synthetic timing rehearsal and staged release · work/tianshi-sites · a5c97b1

Core, publisher, monitor and Management assets now match a5c97b1 on staging. No changes to the staging inventory, operator target registry, Home or public routing. Unit tests, formatting, vet, frontend build and ARM64 build passed. TestStagingTiming passed with the race detector in Debian and without it under a restricted staging account using disposable PostgreSQL 17. Full integration suites previously passed separately at the same application revision and were not repeated for this test-only change. The first publication during worker replacement reported unknown and an input error, followed by healthy publication. Recheck startup handoff behavior before release.

The operator verified disabled pages and paused, unpublished, unapproved checks in the scoped draft. Keep real inventory outside Git. Next prepare an explicit private import plan with tenant and group validation. Review timeout differences, unsupported records, HTTP policy, obsolete services and unassigned entries. No direct import of the review JSON. Do not copy credentials, infer destinations or activate checks.

## Selective offline review and monitor timing · work/tianshi-sites · base fda6420

Offline discovery and private selection are complete. Run python3 deploy/prepare_kuma.py INVENTORY NEW_PRIVATE_DIRECTORY --scope PAGE:ROOT, repeating the option for each approved pair. Inputs are SHA256SUMS and the pages, groups, monitors, monitor-settings and web-targets TSVs. Keep inputs and output outside Git. Only one membership per monitor is accepted. Cross-owner links and cycles stop generation. A scoped draft omits destinations, has disabled pages and paused entries, and is for private review only. Never apply it directly as a configuration. Unassigned checks, DNS types, status codes, URL paths, keyword behavior, TLS exceptions and redirects need separate review.

Management → Monitors now edits cadence and failure threshold through an administrator-only revisioned change. Group permissions and the independent registry stay unchanged. See deploy/README.md before rolling out matching components. Nothing deployed. Next rehearse in staging with synthetic targets. Validate actual publication freshness under maximum load. No cutovers without approval.

Passed Go 1.27 format, vet, unit and race tests, repeated collector checks, command build, frontend build and Chromium layout suite at 360, 1280, 1920 and 3440px, both offline migration tests, status tests and test_preview.py. The development VM passed TestPostgres (including stale edits, upgrades, restore and roles), TestBrowserStore and TestPipelineRecovery (167 and 256 services) under the race detector. Suites ran separately. Build the frontend before replay and include pg_dump and pg_restore alongside the portable PostgreSQL binaries.

## Earlier checkpoint · work/tianshi-sites · implementation 528b796

Staging only. The original Homepage is still serving users. Neither Home nor public Status has cut over. Keep the existing untracked deployment files untouched. See deploy/CUTOVER.md for the rollback plan and the private operator note on the development VM for host details.

**Next task is offline Kuma discovery.** The operator confirmed that the retired container still exists and is stopped. No disk, database or backup has been inspected. Keep it stopped. Confirm the host, container state, storage and mount points, including external volumes. Prefer an isolated read-only copy of a verified backup. Identify the database engine and version before extracting anything. Preserve SQLite sidecars if present. Never run old application code. Report aggregate counts and compatibility first. Keep sensitive data local.

Map reviewed monitor names, types, grouping, thresholds, intervals and page membership separately from Home links. Flag unsupported checks and any differences in semantics. Do not reuse tokens or webhooks, automatically activate targets, publish labels or promise history compatibility. Keep historical data separate until its accuracy and privacy are reviewed.

**Verified so far.** Management runs 3d2f734 with operator-confirmed Pocket ID administrator attribution. Schema v4, private Discord embeds, ordered outbox replay after blocked delivery, native HTTPS canary, persistent restricted relay and guest restart were exercised. The latest preview tool creates an offline visual review and a paused draft only. No real directory entries have been imported.

**Open release gates.** Review the held Home cards, configure fresh least-privilege integrations, verify post-boot proxy and notification delivery, real non-admin group removal, visitor IP restoration and rate limiting, egress controls, independent watcher host loss, scheduled backup and fresh-guest recovery. The existing encrypted backup and key share a guest. Obtain explicit production approval before any cutover.

Full sandbox passed for 3d2f734. Synthetic Chromium conversion and directory preview checks passed for 528b796. Documentation only in this checkpoint. No application tests repeated or infrastructure changed.

## Private Homepage migration preview · work/tianshi-sites

Added isolated preview and draft generation. Synthetic Chromium preview and test_preview.py passed. Guest draft isolation and preview checksum verified. No backend changes or repeat full sandbox. No database or routing changes. Operator confirmed the Permissions display. Next review held entries and locate the retired monitoring data offline. Treat prior credentials and webhooks as untrusted. Keep all private artifacts outside Git.

## Management upgrade and cold start · work/tianshi-sites

Staging core and Management assets updated to 3d2f734. Verified served bundle checksum and OIDC scope request. After a guest reboot all five workers and the restricted relay started automatically. The existing directory returned healthy. The first publication reported unknown until the next publisher cycle, then the HTTPS canary stayed up across successive publications with fresh database observations. Pre-existing kernel mount failures remain outside the application. No application changes since the tested build, so the sandbox was not repeated. Confirm the new profile with the operator and test the proxy path and notification receipt after boot. Keep real inventory and integration credentials private. No cutovers.

## Administrator access summary · work/tianshi-sites

Full sandbox passed including synthetic OIDC group attribution, PostgreSQL 17, Chromium empty-grant identity display and delegated privacy, race tests and alert recovery. No live update. Next verify profile scope consent, name fallback and matching administrator group with Pocket ID on staging. The approved proxy confirmed the persistent relay served a healthy canary. Cold start and live group removal remain pending.

## Staging startup persistence · work/tianshi-sites

All five long-running workers and the restricted status relay are enabled and active. Unit verification passed. The relay uses a dedicated account and denied a non-proxy client. Migration and the old synthetic writer remain inactive. Refreshed encrypted staging recovery material. Operator confirmed Management sign-in after the edge reload. No application changes, so no repeat sandbox run. A shared-guest reboot was not performed. Verify the approved proxy path, cold start, actual visitor IP restoration and rate limiting, then test group removal with a separate non-admin account. No cutovers.

## Staging notifier retry drill · work/tianshi-sites

Enabled the native notifier at boot. Restricted only its network access for ten minutes while the real HTTPS canary stayed healthy. A synthetic private outbox pair survived five failed sends and a notifier restart. Discord accepted Down on attempt six before the first recovery attempt, then the queue emptied. Backoff added about five minutes after connectivity returned. This exercises delivery from the outbox. Check recipient order and duplicates separately. No application changes, so no repeat sandbox run.

Anonymous Management route checks passed. Next review proxy mTLS and rate limiting on the edge, prepare a separate Pocket ID test user, verify boot dependencies for other staging workers and replace the transient status relay before relying on restarts. Refresh recovery materials after worker provisioning. Follow deploy/CUTOVER.md before any route change.

## Discord embeds and native staging probe · work/tianshi-sites

Full Debian sandbox and ARM64 build passed. Native monitor replaced the synthetic always-up writer on staging. Confirmed timed HTTPS observations and notifier privilege boundaries. Native and watcher embeds include routed names or check labels and observation time with mentions disabled. Watcher update requires a separate host installation. Check live receipt and ordered delivery during provider downtime, boot persistence and pinned IP maintenance before release. Earlier rollback archives predate worker provisioning.

## Staging schema v4 · work/tianshi-sites

Staging updated to application e5eb71e after an encrypted rollback backup and isolated database restore. Verified active services, selected systemd protections, frontend delivery, anonymous config denial and advancing synthetic feed. No application changes or repeat sandbox run. Monitoring and notification workers remain inactive. A same-guest key and backup cannot cover guest loss. Next verify real group removal, proxy trust and rate limits, provision least-privilege worker settings, test ordered Discord delivery and cover watcher-host loss. Scheduled backup, guest recovery and production cutovers remain pending.

## Independent cluster rehearsal · work/tianshi-sites

The encrypted synthetic recovery test now stops the source, initializes a second PostgreSQL 17 cluster, recreates the reader role and times the restore. Settings, revision, positive and negative table grants, overwrite refusal and truncated archive refusal passed. Only the shell fixture changed, so application suites were not repeated. A full guest rebuild, systemd backup job and staging v4 migration remain pending.

## Event retention and audit schema v4 · work/tianshi-sites

Full Debian sandbox passed with Go race tests, PostgreSQL 17 upgrades from v1–3, restore and role checks, Chromium mixed permissions, session revocation and draft recovery, layouts, preview and pipeline replay. CSS assertions use Playwright directly under CSP. Event deletion requires admin approval and records the target ID. Retention is manual. No staging update or live tests. Next rehearse encrypted recovery on a fresh guest before a coordinated v4 migration and complete deploy/README.md staging checks. Remaining risks include branding database load, unknown ICMP states, guest egress, general config.save audit granularity and the shared document size limit.

## Encrypted backup tooling · work/tianshi-sites

Synthetic PostgreSQL 17 and age round trip passed for revision, settings, grants, duplicate database refusal and corrupt archive rejection. No timer installed or real data accessed. Next validate the root service, storage policy and timed recovery with matching roles on an isolated fresh guest. Host loss remains uncovered without independent storage.

## Sign-in isolation and draft recovery · work/tianshi-sites

Full Debian sandbox passed with PostgreSQL 17, race checks, Chromium (including expired draft recovery and active revocation), preview and pipeline replay. Private Discord names are snapshots. Generic webhooks retain IDs. No live changes. Next rehearse backups, test real group removal, proxy rate limits and mTLS, effective systemd protections, ten-minute Discord outage ordering and external watcher-host heartbeat. Shared NAT and distributed login pressure remain risks.

## Independent delivery verified · work/tianshi-sites · base cbcda7e

Operator confirmed warnings and recoveries for canary failure, missed feed checks and a real synthetic publisher pause with a stale HTTP 200 response. Fresh publication resumed. ARM64 core cross-build passed. No source changes requiring another sandbox run. Next update isolated staging, verify effective systemd protections (container overrides can disable NoNewPrivileges, ProtectKernelTunables and ProtectControlGroups), test branding through the proxy and review integrations. Host loss, provider outage ordering and production cutovers remain outstanding.

## Independent feed checker · work/tianshi-sites · base 8d11c29

See deploy/WATCH.md for the standalone systemd installer and drills. Four offline Python tests, Bash syntax and systemd-analyze verify on native Linux copies passed. No host installation or real Discord delivery attempted. Next confirm warning, recovery, missed runs and a synthetic publisher stop with the operator. Both timers share a host and systemd, so loss of that host still needs an external heartbeat. Go and UI suites passed at the preceding layout milestone and were not repeated for packaging.

## Release layout pass · work/tianshi-sites · base 6537a4f

Compact Management lists, aligned controls, Home toolbar spacing and a dated Status timeline passed the full Debian sandbox, including 150-service fixtures, four widths, PostgreSQL, Chromium permissions and both replay sizes. No rollout or live provider changes. Next verify actual tab icons, contrast, the branding proxy route with the new build and independent alert delivery. Keep both cutovers pending.

## Independent artwork · work/tianshi-sites · base 0147870

Management → Appearance now lists Home, Management, sign-in and every status page. Sign-in artwork needs administrator approval and has a separate read-only projection at /auth/branding. Page editors use existing presentation grants. Keep the 540 KiB request and 4 MiB total configuration limits in mind. See access/README.md for audiences.

Go formatting, go test ./... and the full Debian sandbox passed with synthetic fixtures, including Chromium at 360/1280/1920/3440, PostgreSQL 17, artwork upload and reload, scoped grants, revocation and pipeline recovery. Live proxy, real identity and browser tab favicon refresh were not exercised in this local milestone. Management authentication and certificate sync are reported working in staging. Next verify the new branding path in staging when authorised and continue Management layout polish. Home and public Status cutovers remain pending.

## Resume here · work/tianshi-sites · base 191c11e

The shared main element capped the authentication screen at 960px while the strip used viewport-based padding. On wide screens the message column collapsed to zero. The fix scopes width and margin to .entryScreen in frontend/base.css. Keep it in source when rebuilding. Regression checks cover both unauthenticated and waiting states.

Verified an isolated frontend build using npm ci, npm run build and test_build.py with Chromium. Home, Management and Status passed at 360, 1280 and 1920px. Isolated authentication layouts were also checked up to 3840px. No Go or directory changes. The backend, PostgreSQL and deployment suites were not rerun for this CSS checkpoint. Recheck the served build after release.

Next read the [appearance milestone](ROADMAP.md). Compare Fairy's sign-in and settings screens before implementing the asset picker. Custom uploads, favicon settings and the broader redesign are pending. Keep sign-in branding separate from authenticated settings and verify site permissions before exposing assets. Preserve the existing group-based Pocket ID design below. Deployment notes and operator-specific evidence stay outside Git.

## Pocket ID groups · work/tianshi-sites · base dd5d351

This supersedes the earlier requirement to obtain the owner's subject. Configure Access.AdminGroups in the private core credential, allow the desired sign-in groups in Pocket ID, and assign per-page groups in Permissions. See access/README.md. Group-enabled sessions last at most five minutes. Conflicting roles deny that page. Existing individual grants stay distinct. Keep group names and real configuration out of Git.

An isolated sandbox clone passed go fmt, go test and the complete deploy/check-sandbox.sh suite including synthetic OIDC login, PostgreSQL restore, page isolation, browser layouts and pipeline recovery. No live identity provider or routing changes. Next verify actual ID-token group names, group removal and cross-page access in staging before rollout. Use GitHub as the checkpoint, the sandbox copy has uncommitted source edits.

## Fairy-style Pocket ID entry screens · work/tianshi-sites

Management now shows a Fairy-inspired full-screen sign-in strip and a waiting-for-access state. The unauthed Management origin serves only its compiled shell and assets after existing origin and proxy checks; configuration, inventory and writes remain session- and permission-protected. Pocket ID groups can restrict client sign-in, while Tianshi administrator identity and per-page roles remain explicit.

Verified with `go fmt ./...`, `go vet ./...`, `go test -count=1 -race ./...`, PostgreSQL `TestPostgres`, browser-backed `TestBrowserStore`, `TestPipelineRecovery`, ten collector stress runs, `deploy/test_status.py`, the Chromium UI suite at 360, 1280 and 1920 pixels, and `test_preview.py`. The command binary also built. The full `deploy/check-sandbox.sh` wrapper was skipped because its `npm ci` would replace `frontend/node_modules` on the shared Windows mount; `npm run build` used the existing locked dependencies instead. Next obtain the owner's Pocket ID `sub` from Data Preview, apply group-based sign-in policy in Pocket ID, then stage the protected client secret and Management route. Public DNS cutover is still separate.

## Separate Home and Management origins · work/tianshi-sites · base ee70c70

Opt-in HomeOrigin separates allowlisted Home routes from Management, which accepts only trusted proxy peers with verified TLS client certificates and still enforces sessions and permissions. Documented exact Status path mappings for per-site domains. Go formatting, unit tests, the full sandbox suite and Linux ARM64 cross-build passed. Live proxy, Pocket ID and per-domain DNS and certificate checks remain pending. Next verify the NGINX host and private upstream route, then stage these routes without replacing existing services.

## Follow-up review · work/tianshi-sites · base b7d428b

The supplied follow-up review found no blocker for isolated staging. Start with the independent scheduler and actual recipient verification in deploy/README.md. Both Python canary tests passed, including a simulated frozen HTTP 200 response and fresh recovery. Go and UI checks were skipped for this documentation and Python test change. No external scheduler, publisher process or Discord destination was changed. Live warning and recovery receipt, missed-run detection and ordered delivery after ten minutes offline remain unverified. Production approval is separate.

## Buffered incident replay · work/tianshi-sites · base b359d6b

The monitor now retains 120 samples per service. The publisher bulk-inserts up to 30,720 samples, applies new transitions in timestamp order and preserves original alert times. Go formatting, unit tests and the complete sandbox suite passed. Both load sizes replayed the full window and a recorded incident during a simulated database outage. Approval expiry still stops probes after 90 seconds. Missing checks cannot be reconstructed. Worker restart clears history in memory.

Next rehearse known failures with an independent checker on another host, measure actual Discord delivery and confirm provider permissions. Live integrations and deployment were skipped under the local-only scope. Keep Kuma retired. Review the retry upgrade note and update the publisher before enabling larger worker exports.

## Notification retry review · work/tianshi-sites · base 1c0e8b5

Go formatting, unit tests and race-enabled TestPostgres passed with advanced retry deadlines, capped backoff, ordered recovery, expiry and restricted roles. Review previously exhausted rows before upgrade. Live Discord delivery and provider credentials remain outside the local suite. Next extend the handoff and repeat the complete sandbox checks.

## Monitoring recovery · work/tianshi-sites · base 0d3e6c2

Go formatting, unit tests and the full sandbox suite passed. The runner requires an explicit TestPipelineRecovery pass alongside TestPostgres and TestBrowserStore. The three tests share a disposable socket-only cluster helper. Synthetic runs at 167 and 256 services verified threshold transitions, database restart, replay, deduplication, public projection, ordered outage and recovery delivery and missing handoff handling.

The handoff keeps eight readings per service. Ten missed rounds displace two per service and can hide short incidents. Review that loss budget before rollout. Next obtain independent review and assess sustained load, network controls, peer mappings, live identity and providers in separately authorised staging. Local tests use synthetic checks and loopback TLS.

## Verify idle-session revocation across identical regrants · work/tianshi-sites

Base 28296c6. The store assigns a generation per uninterrupted issuer and subject grant interval. The gate and editor check it on protected requests. Go formatting, unit tests and race-enabled TestBrowserStore passed, including two idle sessions, a stale write, re-login and mixed permissions. The synthetic issuer leaves live Pocket ID and proxy behaviour for staging. Next exercise monitoring load and recovery.

## Rehearse schema upgrades, backup restoration and runtime grants · work/tianshi-sites

Base cde1d36. Go formatting, unit tests and race-enabled TestPostgres passed. The test compares six restored tables, upgrades v1 and v2, rejects future schemas and exercises core, publisher and notifier privileges using SET ROLE. OS peer mappings and production backups require staging. Browser checks deferred to the session milestone. Next verify idle revocation.

## Spacing and transparency · work/tianshi-sites · base e308c75

Management → Appearance now previews and saves independent panel transparency, button transparency, fill and text colours. Home keeps cluster totals in the toolbar with aligned meters. Management uses smaller white row actions and wider spacing. Go formatting, unit tests and the full sandbox suite passed, including PostgreSQL persistence and independent Home and Management settings. Review contrast on actual wallpapers before rollout. Live infrastructure checks remain outside this synthetic review.

## Dark UI and white actions · work/tianshi-sites · base 18f737d

Restored dark defaults and Home wallpaper. Management action buttons use solid white with dark text. Verified the frontend build, nine Chromium scenarios and both preview sizes. Backend suites skipped for this presentation-only correction. Next review the refreshed demo and custom theme contrast.

## Flat panels and cluster toolbar · work/tianshi-sites · base 74664d3

Home, Management and Status default to white panels on a neutral canvas. Existing explicit themes take precedence. Home shows uptime directly and previews Proxmox totals beside search. An optional pinned proxmox integration reads one approved node independently. Existing ClusterStats selections still move totals onto cards. Clear those selections for toolbar placement. Go formatting, unit tests and the full sandbox suite passed. Live node access was skipped for synthetic testing. Next review the light theme and toolbar on the target screens.

## Home integrations · work/tianshi-sites · base 9c404ab

Management now opts visible services into card statistics and Home uptime separately. See deploy/README.md for provider credentials, pinning and the Homepage Custom API mapping. Review the synthetic AdGuard card and dismissible outage at the Home preview. Only named down services appear in the banner. Reloading resets dismissal.

The full sandbox passed including PostgreSQL outage expiry, editor persistence and Chromium dismissal. Adapter fixtures cover all ten new providers. Local HTTPS tests cover AdGuard and library requests. Live providers and external Homepage were skipped to keep testing synthetic. Next verify provider versions and measure the 24-hour aggregate under representative concurrency. TrueNAS requires REST v2 support. Large provider responses above 8 MiB fail closed.

## Status graph and Home metrics · work/tianshi-sites · base 91a04fc

Status uses a compact availability strip and expandable daily response graph. Home can place the existing Proxmox cluster reading on selected service cards instead of the toolbar. Enable Proxmox in Home widgets first. Every selected card shows the same cluster totals. The sandbox suite, Go formatting and unit tests passed. Rebuilt and repeated all nine layout checks after correcting chart overflow. Synthetic data only. Live API and proxy testing require a separate environment. Next review the demo and select additional providers with explicit Home fields.

## Session revocation · work/tianshi-sites · base 23674b0

The gate now drops a session when a protected request observes loss of all access. A failed grant lookup also requires fresh login. Revocation and restoration between requests can go unobserved. Next review grant versioning for idle sessions. Go formatting, unit tests and the complete sandbox suite passed, including PostgreSQL-backed Chromium regrant and fresh login. Live issuer and proxy checks remain pending because the sandbox uses synthetic identities and loopback TLS.

## Debian sandbox · work/tianshi-sites · base 5a8f421

Use the shared checkout and the WSL2 instructions in deploy/README.md. The complete sandbox suite passed with PostgreSQL 17 over Unix sockets, including editor persistence, mixed grants, logout and active revocation. Go formatting and unit tests passed. The browser fixture accepts a loopback test certificate and simulates identity. Live Pocket ID, proxy TLS, staging and deployment remain outside this local run. Next verify session behaviour after granting access again.

## Home refresh · work/tianshi-sites · after 49a7982

Continue from this branch in a fresh clone. Home now tracks temporary collapse by unique group name across background reordering. Renaming a group can reset its expansion state. Chromium reproduced the old failure before the fix. All nine browser scenarios and both preview sizes passed after rebuilding, including keyboard toggling, long names, Escape and a mocked Google search. No real search left the sandbox.

The next priority is running the full PostgreSQL suite in a socket-capable sandbox. Keep the existing VM working tree untouched. No deployment.

## Delegated browser checks · work/tianshi-sites · after afb0c85

TestBrowserStore now runs a separate mixed editor, viewer and responder scenario after the original persistence assertions. It exercises denied login, page isolation, allowed edits, page-wide incidents, partial and final revocation, sign-out and Home access. The fake issuer accepts synthetic test codes only in this test fixture.

Go build, vet, race tests, ten collector runs and offline UI checks passed. Both browser workflows passed with a temporary in-memory Go test overlay replacing database startup and storage. This overlay is excluded from the repository. PostgreSQL 17 initialised but the sandbox denied Unix socket creation. Rerun bash deploy/check-sandbox.sh on a socket-capable sandbox with PGBIN and PYTHON set. Actual PostgreSQL integration, live Pocket ID, reverse proxy and staging remain unverified. No deployment.

## Sandbox verification · work/tianshi-sites · base 9cc9a07

The verification scripts now resolve Chromium on PATH, including the PostgreSQL editor test. Go 1.27.4 unit tests, the canary test, locked frontend install, TypeScript build, nine Chromium layout scenarios and both preview widths passed in a fresh clone. The race and database suites are tracked separately. Next exercise delegated sessions with a simulated identity and disposable PostgreSQL. No staging, live provider checks or deployment.

Resume from the tip of GitHub branch work/tianshi-sites. The VM review checkout has uncommitted changes with different local Git history. Use a fresh clone for the next session. Checkpoint 9cc9a07 added opt-in ICMP via iputils, Discord cooldowns and queue counts. Offline tests only. See ROADMAP.md and deploy/README.md before staging. No production changes or real credentials.

**Schema v3 required for page alerts.** See deploy/README.md for the staged migration and notifier view grant. Management → Status pages → Discord controls opt-in per site. Configure credentials only in the notifier. No live webhooks configured.

Home layout and clock options live under Management → Widgets → Home widgets → Edit. Group collapse is temporary and search opens matches. From All services use the Home, public, private and paused filters or open a monitor directly. Status search and state filters affect only the service list. Health totals and notices always reflect the whole page.

See [ROADMAP.md](ROADMAP.md) for the full release checklist. The latest local branch extends the checkpoint below. Responders can create and update page-wide notices in the incident timeline on assigned pages. Only administrators edit service-specific events. Additional page and responder maintenance does not suppress installation alerts. Unpublish everywhere also removes draft listings. No rollout has taken place.

**28 December 2026 · sandbox changes based on 84400944.** No production deployment. Home and its directory are accessible to every allowlisted client, including delegated users. Keep the network boundary in mind before granting proxy or VPN access. Management still requires Pocket ID. The full inventory is administrator-only.

Status freshness uses the response Date and Age headers with elapsed browser time. Preserve Date at the proxy. Unpublishing on the default page retains scoped events but hides them there. Republishing restores them. Extra sites are independent. Search the inventory by public page path to check visibility. Optional Discord delivery is installation-wide and carries internal service IDs. See deploy/README.md.

## What changed

- Integrated the review branch with the Go collector, observation history, alert delivery, service groups, separate React builds, operator role templates and synthetic preview. Home uses a wide layout and service icons. Management keeps a collapsible sidebar and now uses a responsive two-column service editor with persistent actions.
- Appearance includes presets, text and panel colours, font family, size, JPEG wallpaper, dimming and a preview. Status pages has per-site titles, notices, public labels, service selection and optional history. Root remains at / and additional pages use /status/slug/ with relative assets. Additional sites do not inherit global incidents.
- Monitors shows recent readings, filters and pause/resume. A service still requires a separately approved registry target. Never use a user-entered service URL as a probe target.
- Permissions stores exact Pocket ID issuer, subject, stable page ID and role in the revisioned configuration. Only installation administrators belong in Subjects. A subject listed there retains full access regardless of grants. Assign other subjects separately for each page. Viewers can inspect assigned settings. Editors can also change the title, theme and public notice. Only administrators control service assignments, addresses, publishing, grants, monitors and the private directory. Published pages remain public. Home requires an approved IP only.
- The preview is read-only. Check /manage/ on loopback port 8765 and / plus /status/studio/ on 8766. The demo has no real identity provider or storage.

## Next steps in order

1. Verify the working tree and revision before syncing changes across accounts.
2. Run deploy/check-sandbox.sh with PGBIN and PYTHON set. Confirm the PostgreSQL libraries resolve and inspect gofmt output.
3. Review with Claude. Exercise two sites with different editors, a mixed viewer/editor, an unassigned account, revocation during an active session, forged writes, stale revisions, public projection, disabled sites, stale snapshots and wallpaper isolation. Check mobile, keyboard navigation and colour contrast. The browser store fixture uses the database-backed management routes with a synthetic owner. Add end-to-end coverage of delegated Pocket ID sign-in and logout before rollout.
4. Before starting sandbox workers provision /var/lib/tianshi/control owned by publisher with monitor group read/traverse and setgid mode 2750. The private core role needs SELECT on tianshi.observations. Test least privilege, control expiry after 90 seconds, unknown state, alert delivery and pause/resume with synthetic targets. Review configuration size limits and publication failure handling.
5. Next product work includes site-specific incident timelines and maintenance, optional custom domain mapping with explicit host isolation, richer monitor setup within the approved registry and finer-grained permissions for other modules. Validate live Pocket ID, reverse proxy, TLS, weather and Proxmox separately. Require reviewed backups, rollback and migration rehearsal before any production change.

## Earlier review history


## Sandbox progress

The VM operator reported a successful Go build and vet with VCS stamping disabled, race tests, ten collector runs, TestPostgres, frontend type checking and build, nine browser layout checks and both preview widths on the integration sources. TestBrowserStore completed the Python scenario but the final Go assertion expected six writes after three group actions were added. The updated assertion expects nine and checks group membership. The VM operator reran TestBrowserStore with the race detector at 19d85a6. It passed in 24.89 seconds. Loopback TLS certificate warnings appeared during the test. The browser fixture ignores HTTPS errors, so this does not verify live TLS. Live integration, service startup and deployment remain unverified.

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
3. Run the [baseline checks](REVIEW.md) on main. Repeat on this integration branch in a separate worktree. Record commit IDs, tool versions, actual passes, skips and failures. Separate pre-existing failures from new regressions.
4. Review the collector and complete milestone 1 below before connecting any network checks. Keep release changes separate from development.

## Where the application lives

| Area | Implemented in source | Still open |
| --- | --- | --- |
| Home | [Directory](frontend/home.tsx), search, groups, compact mode, page theme and [widgets](widgets.go) | Compare layout and interactions to the approved reference. Test unavailable and stale providers. |
| Management | [Editor](frontend/management.tsx), [typed changes](store/editor.go), group visibility, services, UTC events, themes and widgets | Test ordering, moves, empty-group deletion, JPEG handling and public confirmation |
| Private access | [Gate and OIDC](access/README.md), source restrictions, approved accounts, session and CSRF checks | Real issuer and proxy verification, session restart behaviour in the deployed topology |
| Storage | [PostgreSQL](store/README.md), revisioned configuration, transactional audit records | Verify v2 migration, history retention, runtime grants and restore rehearsal |
| Public status | [Projection and atomic publisher](publish.go), [read-only handler](public.go), [reader](frontend/status.tsx), events and expiry | Reviewed public text, measured history, service startup and read-only mounts |
| Monitoring and alerts | Pinned probes, private handoff, observation store, transactional outbox and webhook | End-to-end tests, grants, workload limits and live configuration |

## Design and trust boundaries

Use [Tianshi-Groups.html](Tianshi-Groups.html) for the approved Home, Status and Management interactions. Its combined screens and simulated metrics are design examples. Keep the three React builds separate. The current build uses TypeScript and plain CSS. Tailwind appeared in the initial plan and is not installed.

Target one unprivileged Debian guest with native systemd services. Reuse an existing guest only after review and backup. Run core, monitoring, publishing, public serving and notifications with separate permissions. Keep the worker movable to a separate guest if outbound restrictions cannot be enforced.

- Home requires an approved source. Management additionally requires explicit issuer and subject approval through Pocket ID. Keep authentication in the application. No default administrator or fallback password.
- PostgreSQL uses local Unix sockets and peer authentication only. Separate migration ownership from runtime permissions. Keep the monitor and public process away from the database.
- The private publisher needs configuration and readings. Decide how it receives the minimum data before assigning service permissions. The runtime uses a private measurements file. Review access controls and integrity before enabling it.
- The public listener receives only the status build and read-only generated snapshot. No management routes, credentials, private assets or request-triggered checks.
- Review proxy, guest firewall, same-bridge traffic, IPv4, IPv6 and tailnet permissions independently. Keep real topology, addresses and incident details private.

## Remaining acceptance checks

### 1. Collector and publisher

- [ ] Run the concurrency suite repeatedly. Exercise deadline, cancellation, restart, duplicate-start and read-copy behaviour.
- [ ] Verify approved HTTP and HTTPS endpoints with synthetic fixtures and independent egress restrictions. Check pinned addresses, certificates, redirect refusal, polling rates and rejection of unapproved destinations.
- [ ] Test the handoff through Ingest, StatusFromFiles and the compiled browser. Stop the worker and publisher separately. Record the observed expiry times.

### 2. History and notifications

- [ ] Rehearse fresh and v1 migrations, grants, duplicate observations, stale inputs, UTC rollover, retention and recovery from backup.
- [ ] Check the opt-in chart and latency graph using known time series. Measure 30-day query cost under representative load.
- [ ] Simulate a webhook receiver. Verify maintenance, failure thresholds, recovery, exhausted retries, duplicate delivery and restart with pending events.

### 3. Management and visual acceptance

- [ ] Exercise the group editor, simultaneous changes and safe deletion for both group types. Verify persisted order and membership after reload.
- [ ] Verify public confirmation, text rendering and history visibility, including formerly hidden groups. Review existing public fields before importing any past configuration.
- [ ] Test malformed and oversized JPEGs, metadata removal, replacement, old image removal and separate page themes. Check configuration and snapshot size.
- [ ] Compare all three builds with the approved reference on mobile and desktop. Review keyboard focus, contrast and long strings. The history view uses a fixed 30-day window. Visual parity has not been signed off.

### 4. Operations

- [ ] Verify role isolation, proxy client certificates, Pocket ID, service supervision, widget permissions, read-only mounts and all [release checks](REVIEW.md).
- [ ] Arrange independent review, backup restoration and parallel testing before controlled migration. Keep infrastructure details private.

## End-of-session record

Update this file with the exact branch and commit, changed behaviour, checks run and skipped, unresolved decisions and the next reproducible action. Record whether changes reached GitHub, the sandbox or a deployment separately. Keep raw test output and operational evidence private.

## Local visual preview

After building the frontend run `python3 frontend/preview_local.py`. Use 127.0.0.1:8765 for Home, /manage/ on the same origin for Management and 127.0.0.1:8766 for Status. Use SSH local forwarding when remote. This helper serves compiled assets with fictional data, rejects writes and never loads credentials. Home retains its external Google search action on Enter. Use only synthetic queries. Stop with Ctrl+C. Routing was checked using placeholder assets. Verify the actual builds on the VM.

## Interface review · review/tianshi-integration

Management now separates names, group subtitles, visibility and actions. Home and Management share a local icon picker with 12 built-in glyphs, an initial fallback and PNG uploads limited to 128 × 128 and 16 KiB, re-encoded by the server. Review total configuration size when adding many images. Icons stay out of public snapshots.

Appearance → Status → Edit sets the public header and browser tab title. Changes require public confirmation. A blank title restores Tianshi. The read-only preview uses the TIANSHI_PREVIEW_TITLE environment variable and synthetic icons. Restart it after rebuilding.

Local checks cover TSX transformation, preview fixtures and stylesheet partitioning. Rebuild and rerun browser, Go and integration tests on the VM. Earlier passes predate these UI changes. Check long labels, mobile wrapping and contrast on custom backgrounds.

Home again uses the approved fluid width with 12–48 px side gutters. The browser suite checks the rendered margins at 360, 1280 and 1920 px. Rerun frontend/test_build.py after rebuilding. Management and Status retain their own widths.

## Homepage-compatible icon names · review/tianshi-integration

Management → All services → Edit accepts Dashboard Icons names (PNG default, SVG or WebP), sh- for selfh.st, mdi- and si- for vectors with optional six-digit hex colour. Use Preview icon to check before saving. Local icons and PNG uploads still work. Remote images disclose the requested name and browser IP to jsDelivr. The private UI restricts image sources to four catalogue paths. No arbitrary URLs, server fetching or public status icon requests. Vector masks require browser and CDN CORS support. Check on the VM after rebuilding. Local checks cover URL resolution and syntax only.

## Fairy styling and navigation · review/tianshi-integration

Management has a 264 px sidebar, a 64 px rail and a mobile dialog, with separate Home and Status membership filters. Home keeps the fluid, wallpaper-backed directory. Public Status uses local SVGs for health and events. Private catalogue icons never enter the public feed. Existing theme choices take precedence over new defaults. Check keyboard navigation, 360/1280/1920 layouts, dark and light backgrounds and confirmation dialogs. Local checks cover syntax, mock rendering and stylesheet separation only. Rebuild and run the Playwright suites on the VM.
