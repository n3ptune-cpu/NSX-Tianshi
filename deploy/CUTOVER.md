# Home and Status cutover rehearsal

Use synthetic fixtures on isolated listeners first. Keep DNS, certificates, IP lists, upstream addresses, service inventories and evidence outside Git. Obtain separate approval for each cutover.

## Before either change

1. Freeze edits. Refresh the encrypted rollback bundle after provisioning workers. Include role definitions, peer mappings, unit overrides, pins and external certificates in private recovery records. Check the key and restore the current revision, audit, history and outbox into isolation. Reconcile pending notifications before any restored worker starts.
2. Verify boot dependencies for the database, network, core, publisher, monitor, status and notifier. A running static unit needs a persistent dependency to start after reboot. Replace transient relays with reviewed persistent transport. Confirm only one writer owns the measurements file. Rehearse a restart in isolation and confirm the independent watcher sees new timestamps.
3. Keep Management on its own HTTPS origin. Confirm TLS upstream verification, client certificate enforcement, trusted client address overwrite, rate limits and no callback queries in logs. Anonymous configuration must return 401. Directory, uptime and public feed requests must return 404 on Management.
4. With a separate non-admin account, check the exact Pocket ID group claim. Grant access to one test page and check denial on another. Remove the group in Pocket ID, verify the existing session stops by the five-minute deadline and verify a fresh login cannot access the page. Test immediate removal through Management separately. Preserve the administrator account.

## Boot rehearsal

Use instance-specific systemd drop-ins. Keep the migration job manual. Add an Install section with WantedBy=multi-user.target to each long-running instance and configure both Wants and After for its dependencies. Use the actual peer-only PostgreSQL cluster unit on the guest.

| Instance | Startup dependencies |
|---|---|
| Core and notifier | Database cluster and network-online.target |
| Publisher | Database cluster |
| Status | Publisher |
| Monitor | Publisher, Status, network-online.target and the private network service used by its targets |
| Optional status relay | Status and network-online.target |

Use a dedicated non-login relay account and restrict the listener to the approved proxy peer. Preserve the loopback Status listener. Disable conflicting synthetic writers before switching to the native monitor. Keep credentials and site-specific overrides outside the repository.

Verify unit syntax with systemd-analyze verify and inspect the effective Wants, After and sandbox properties. Confirm each instance is enabled and active. Startup ordering alone does not establish readiness. In an approved reboot window verify the database socket, fresh observations, advancing publication timestamps, relay access from the proxy, denial from a different peer, independent checks, Management sign-in and the existing directory. Check for restart loops and unexpected queued alerts before declaring the rehearsal complete.

## Home

### Private directory preview

Run `python3 prepare_home.py /private/services.yaml /usr/share/tianshi/home /private/new-review` on the owner-controlled guest with PyYAML installed and trusted built Home assets. The output directory must be new. Use only a trusted local Homepage services file. Keep all outputs outside version control.

- preview.html shows original names, descriptions and catalogue icons, including cards held for review. It uses placeholder links and no widget credentials or live readings. The browser may load catalogue icons from jsDelivr. Treat the preview as private.
- draft.json contains private links with provisional IDs based on source order. Groups are hidden and cards are paused, invisible on Home and unpublished. It is a review file only. Do not replace the configuration document with it. Check descriptions, paths, duplicates and identifiers before any merge.
- review.json lists exceptions by group and row position, starting at one. Resolve retired Kuma references and links with query strings or fragments manually. Monitoring targets and integration credentials are separate operator decisions.

After building the frontend, run `python3 deploy/test_prepare_home.py` from the checkout with Playwright and Chromium. Tests use fictional entries.

### Private routing

Keep the current directory available during rehearsal. Bind the candidate HTTPS ingress only on the approved private network. Use a certificate trusted by those clients for the configured Home hostname. A private DNS alias alone does not establish certificate trust. If using a reverse proxy, give it its own trusted client certificate and explicitly configure the proxy peer in core. Overwrite X-Real-IP using the actual client address. Never accept a client-supplied forwarding chain.

| Test | Expected result |
|---|---|
| Approved client requests /, /app.js and /app.css | 200 with correct media types |
| Approved client requests /api/directory and /api/uptime | 200 with only intended directory data |
| Disallowed client over IPv4 and IPv6 | No Home content, including with a forged X-Real-IP |
| /api/manage/config, /auth/login and /status.json | No private management response, sign-in or status feed |
| Management link | Opens the separate authenticated Management origin |

Review hostnames, icons and statistics with an allowed user. Keep integration secrets out of the browser. Confirm independent API credentials are narrowly scoped. After approval switch only the private route. Preserve the old directory container, bind mounts, image and restart policy. If access, certificate or layout checks fail, restore the previous private route and verify the old directory is healthy.

## Public Status

Use a separate HTTPS virtual host per domain. Pin its upstream to one published page. For the default page map the four browser paths unchanged. For another page use its exact configured slug in all four upstream paths. Never derive the slug from a request header.

| Browser path | Additional page upstream |
|---|---|
| / | /status/SLUG/ |
| /app.js | /status/SLUG/app.js |
| /app.css | /status/SLUG/app.css |
| /status.json | /status/SLUG/status.json |

Allow only GET and HEAD on these exact paths. Return 404 elsewhere. Verify the certificate and hostname before switching DNS using a private address override on the test client. Check the HTML, script, CSS and JSON content types, approved labels, events and timestamp freshness. Use different synthetic labels on two pages to verify isolation. Confirm another page's slug, Home APIs, authentication and Management are unreachable. Review the upstream transport and source restriction separately from browser TLS.

After approval switch one domain at a time. Keep the existing independent check while validating a second check against the public origin. On stale data, unexpected exposure or routing failure, withdraw the affected route immediately and restore the last verified safe configuration or a static maintenance response. Do not revive a retired monitor or expose private services as a fallback.
