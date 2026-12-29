# Tianshi release checklist

This is a development build. Checked items describe code in the sandbox. Live acceptance is tracked separately. Tianshi watches, Fairy controls.

## Next milestone — Fairy-inspired appearance across the suite

- [x] Fix the collapsed sign-in and waiting strips on wide screens. Check usable text width in Chromium.
- [ ] Start with Management → Appearance. Give Home, Management and each status page independent settings for wallpaper, logo, favicon, colours and panel opacity. Include image previews, positioning, replace, remove and reset. Persist changes across reloads without editing files.
- [ ] Let administrators customise the pre-login wallpaper and icon. Use a full-width bottom strip with horizontal text and a clear Pocket ID action. Keep the waiting state, keyboard focus and mobile layout readable. Explain which artwork is visible before sign-in.
- [ ] Design the asset permission model before enabling uploads. Validate image type, dimensions and size, re-encode raster images and isolate assets by audience. Only publish explicitly selected public artwork. Test that anonymous users and other sites cannot retrieve private assets.
- [ ] Management — align sidebar, menus, forms, search and table controls. Give sparse lists a compact layout. Keep filters and common actions accessible with many services. Test empty, one-row and busy lists.
- [ ] Home — retain dense groups and quick links, Google search, automatic five-minute weather and cluster-wide Proxmox usage at the top. Test realistic service counts and narrow displays without clipping.
- [ ] Status — refine grouped uptime bars, availability summaries and dated incident and maintenance timelines. Keep public labels independent of internal service details.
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

- [x] Retain an hour of recorded samples at nominal cadence and replay buffered incidents with original timestamps. Verify expired control prevents probing.

- [x] Retry failed notifications for up to a day with capped backoff and shorter waits during a backlog.
- [ ] Start staging with the independent checker on another host. Prove warning and recovery reach the recipient during a publisher stop and restart. Verify missed-run alerts before proceeding.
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
- [ ] Rehearse an outage and recovery in a test channel, including provider downtime and duplicate delivery.
- [ ] Run an independent freshness and canary check from NSX-FONTAINE. Alert independently of Tianshi if the feed is stale or checks stop.

## Deployment gates

- [x] Verify idle-session revocation across identical regrants in the local synthetic sandbox.

- [x] Rehearse schema upgrades, backup restoration and runtime grants in the local synthetic sandbox.

- [ ] Confirm old Kuma credentials and webhooks were rotated with their owners. Review outstanding incident follow-up privately. Migrate only reviewed targets.
- [ ] Back up the existing guest. Stage native systemd roles in an unprivileged Debian LXC on NSX-SNEZHNAYA. Verify socket-only PostgreSQL, peer mappings, control directory, separate grants, migrations, retention, restore and rollback.
- [ ] Verify NGINX trust boundaries, proxy certificates, OpenWrt and host egress rules, IPv4, IPv6 and tailnet isolation. The public listener must serve only public assets and snapshots.
- [ ] Verify logs capture host, actor and configuration changes without tokens. Review alert and database retention and test restart and stale control behavior.
- [ ] Conduct independent review, confirm the MIT licence and AI-assisted development disclosure are present in release assets, update the handover and obtain release approval before publishing or cutting over DNS.
