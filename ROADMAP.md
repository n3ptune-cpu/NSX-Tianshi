# Tianshi release checklist

- [x] Separate paused Kuma inventory from ordinary Home groups and services in Management.

- [x] Rehearse monitor rollback with synthetic credentials and verify the Management staging release with page probing disabled.
- [ ] Rehearse a coordinated multi-role downgrade before enabling shared page policy.

- [x] Support one operator-owned network policy credential shared by core and monitor while retaining existing inline configurations.

- [x] Switch between editable status pages directly from the monitor list. Exclude read-only and responder pages and lock switching during edits.

- [x] Add monitor search, health filters, recent results and latency to page management. Keep selected shared services visible during search and preserve default timing on edits.

- [x] Allocate ranges and capacity per named page in Management. Test scoped editing, worker scheduling with synthetic results, quota isolation and public output.
- [x] Run 32 TCP checks on isolated listeners, withdraw a page and check dispatch and in-memory cleanup under the race detector.
- [x] Add an administrator workflow to move eligible paused Kuma placeholders into page monitoring with ownership and network checks.
- [ ] Review sustained dispatch at full capacity and the remaining non-TCP protocols.
- [ ] Verify older import ownership, pins, timing and behavior privately before moving staged records. Review how installation network policy changes can avoid routine file edits.

- [x] Build initial page-scoped monitor editor and worker policy checks behind disabled-by-default rules.

- [x] Verify staging IPv4 ping socket access for the monitor and denial for core without transmitting probes.

- [x] Generate private scoped destination worksheets offline without probing or approving targets.

- [x] Verify the policy-capable staging monitor with the existing canary while imported checks remain paused.

- [x] Add nested offline counts and a revision-bound staging importer with explicit holds and disposable PostgreSQL coverage.

- [x] Support pinned DNS A, exact HTTP status lists, one approved same-origin redirect and bounded worker deadlines.

- [x] Generate a private Homepage preview and paused draft without importing widget credentials.
- [x] Generate private offline Kuma previews and paused review drafts scoped to selected page and parent group pairs.
- [x] Add administrator-only per-monitor cadence and consecutive failure settings with a fixed operator target registry.
- [x] Rehearse mixed cadence and publication freshness with 256 synthetic checks in staging before upgrading the matching components.
- [ ] Check initial publication during coordinated restarts and verify multi-page freshness before production.
- [ ] Verify runtime health aggregation for nested groups separately from offline counts.
- [ ] Review held Home links, configure approved integrations and preview the populated directory before cutover.

- [x] Show the signed-in administrator and verified source of access separately from editable page grants.

- [x] Format native and independent Discord alerts as embeds and verify a pinned staging HTTPS probe.

- [x] Rehearse the v4 migration on staging after restoring the encrypted database into an isolated PostgreSQL cluster.

- [x] Restore an encrypted synthetic backup into a new peer-only cluster with the source offline.

- [x] Cap event creation at 100 per page and 500 overall. Allow approved admin deletion with transactional audit in schema v4.

- [x] Provide encrypted backup timer templates and a tested socket-only recovery script. Fresh-guest drill pending.

- [x] Limit pending logins per client, resume expired drafts with identity checks and label private Discord alerts.

This is a development build. Checked items describe code in the sandbox. Live acceptance is tracked separately. Tianshi watches, Fairy controls.

## Next milestone — Fairy-inspired appearance across the suite

- [x] Fix the collapsed sign-in and waiting strips on wide screens. Check usable text width in Chromium.
- [x] Management → Appearance provides independent wallpaper positioning, logos, favicons, colours, transparency, previews, replacement, removal and reset. Each status page has its own presentation and notice.
- [x] Administrators can approve separate artwork for the sign-in and waiting strip. The editor identifies who can see it.
- [x] Keep artwork inside its owning theme. Validate and re-encode PNG icons and JPEG wallpaper. Restrict changes by page and project sign-in and public artwork separately.
- [ ] Check the sign-in artwork route through the staging proxy and review favicon changes in actual browser tabs.
- [x] Align Management controls and verify compact empty, filtered and busy lists.
- [x] Check Home at 150 services with narrow layouts, search, cluster totals and existing weather refresh.
- [x] Refine grouped Status history, compact filters and dated timelines with active events first.
- [ ] Review all surfaces with synthetic fixtures at phone, laptop, desktop and ultrawide sizes. Check keyboard navigation, contrast on light and dark wallpapers, missing artwork and browser favicon refresh.

## Private directory and management

- [x] Support separate origins for allowlisted Home and mutually authenticated proxy access to Management.

- [x] Add an expandable response-time graph and optional Proxmox cluster statistics on Home service cards.
- [x] Add AdGuard Home, Pi-hole, TrueNAS, Jellyfin, Plex, Portainer, Sonarr, Radarr, qBittorrent and Home Assistant card adapters.
- [x] Add opt-in Home uptime API, 24-hour sample success and dismissible outage banner.
- [x] Display uptime directly on Tianshi Home, restore cluster toolbar defaults and support optional pinned Proxmox nodes.
- [x] Restore dark defaults and Home wallpaper with solid white Management action buttons.
- [x] Refine toolbar and action spacing and add per-page panel and button transparency with a live appearance preview.
- [ ] Review the refreshed preview and verify provider compatibility, starting with AdGuard Home.

- [x] Verify mixed grants, logout and active revocation in Chromium against disposable PostgreSQL 17 with synthetic identities.
- [x] Require fresh sign-in after the gate observes final revocation, even if access is restored.

- [x] IP-only Home and Pocket ID management with no local administrator password. Keep the service inventory restricted to administrators.
- [x] Search, Google fallback, grouped services, compact layout, per-page themes, icons and custom JPEG wallpapers.
- [x] Independent status pages with public labels, service selection, history, notices and page-specific incident and maintenance timelines.
- [x] Per-page viewer, editor and responder grants. Keep membership and target selection administrator-only.
- [x] Fairy-style Pocket ID sign-in and waiting-for-access screens with server-protected Management APIs.
- [x] Search service publication paths and remove a service from all public pages and drafts in one change.
- [ ] Rehearse mixed grants, revocation during live Pocket ID sessions and issuer outages behind the actual proxy.
- [ ] Review the three layouts with realistic service counts, keyboard navigation, contrast, long names and phone widths. Verify automatic Google search, five-minute weather refresh and cluster totals from one read-only Proxmox token.
- [ ] Review custom domains separately. Until then use one public host with /status/slug/ routes.

## Monitoring and notifications

- [x] Package independent feed and missed-run timers, Discord retry handling and a rehearsal guide in deploy/WATCH.md.

- [x] Retain an hour of recorded samples at nominal cadence and replay buffered incidents with original timestamps. Verify expired control prevents probing.

- [x] Retry failed notifications for up to a day with capped backoff and shorter waits during a backlog.
- [x] Independent warning and recovery confirmed for synthetic failure, missed feed runs and stale publication during publisher stop and restart.
- [ ] Then stage Pocket ID, read-only Proxmox and Discord in order. Block staging Discord delivery for ten minutes and verify ordered outage and recovery messages. Keep other providers disabled unless the AdGuard card is needed. Keep Kuma retired and require production approval last.

- [x] Rehearse database and handoff outages at 167 and 256 services, including replay, history gaps and ordered delivery in the synthetic pipeline.

- [x] Approved HTTP and HTTPS checks, bounded execution, pause and resume, failure thresholds, 30-day UTC history and outage/recovery delivery.
- [x] Optional Discord payloads with mentions disabled. Keep the installation-wide channel private.
- [x] Add pinned TCP, DNS TXT and TLS expiry registry checks and a standalone external canary checker.
- [x] Optional pinned ICMP, Discord 429 cooldowns and admin queue counts.
- [ ] Verify guest ping permissions, allowed destinations, denied egress and threshold behavior in staging.
- [x] Add compressed-time collector tests for 167 and 256 slow monitors and an admin warning for exhausted deliveries.
- [ ] Confirm active migration count. Measure full-stack throughput and observation loss during publisher downtime in staging.
- [x] Add per-page Discord destinations with public labels, separate retries and scoped maintenance.
- [ ] Rehearse rate limiting and delivery backlogs with the provider. Never pass webhook secrets to browsers.
- [x] Confirm ordered private Discord acceptance across ten minutes of blocked notifier egress and a notifier restart.
- [ ] Rehearse an outage and recovery in a test channel, including provider downtime and duplicate delivery.
- [x] Run an independent freshness and canary check on a separate host. Alert independently of Tianshi if the feed is stale or checks stop.

## Deployment gates

- [x] Enable staging workers and a persistent source-restricted relay. Verify systemd dependencies and unit syntax.
- [x] Rehearse a staging cold start and verify worker startup, directory recovery and fresh observations.
- [ ] Confirm post-boot proxy access, alert receipt and Pocket ID profile display.

- [x] Verify idle-session revocation across identical regrants in the local synthetic sandbox.

- [x] Rehearse schema upgrades, backup restoration and runtime grants in the local synthetic sandbox.

- [ ] Confirm old Kuma credentials and webhooks were rotated with their owners. Review outstanding incident follow-up privately. Migrate only reviewed targets.
- [ ] Back up the existing guest. Stage native systemd roles in an unprivileged Debian LXC on NSX-SNEZHNAYA. Verify socket-only PostgreSQL, peer mappings, control directory, separate grants, migrations, retention, restore and rollback.
- [ ] Verify NGINX trust boundaries, proxy certificates, OpenWrt and host egress rules, IPv4, IPv6 and tailnet isolation. The public listener must serve only public assets and snapshots.
- [ ] Verify logs capture host, actor and configuration changes without tokens. Review alert and database retention and test restart and stale control behavior.
- [ ] Conduct independent review, confirm the MIT licence and AI-assisted development disclosure are present in release assets, update the handover and obtain release approval before publishing or cutting over DNS.
