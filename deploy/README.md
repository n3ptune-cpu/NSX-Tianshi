# Sandbox runtime and review guide

## Page-owned monitoring

The installation defines the outer network boundary. Core and monitor need matching
private `PageRules` settings. Omission disables new page checks. The following
synthetic example reserves four check slots across two protocols in one zone.

```json
{
  "PageRules": [
    {"Zone":"demo","Limit":4,"Kind":"tcp","Network":"192.0.2.0/28","Port":443},
    {"Zone":"demo","Limit":4,"Kind":"https","Network":"192.0.2.7/32","Port":443,"Host":"web.example.invalid","Path":"/health"}
  ]
}
```

### One policy for both roles

For a new installation, keep the JSON object above in a single root-owned
`/etc/tianshi/page-policy.json` (0600). Install `deploy/page-policy.conf`
(0644) in both `/etc/systemd/system/tianshi@core.service.d/` and
`/etc/systemd/system/tianshi@monitor.service.d/` only. Omit `PageRules`
from both role settings. Keep the drop-ins with your unit backups and the
policy with the encrypted settings backup.

Existing installations can keep identical inline lists. To convert in an
isolated rehearsal, first compare both lists and resolve any differences.
Back up both settings, stop both roles, upgrade both binaries together and
move the agreed list to the shared credential. Install both drop-ins, reload
systemd and start both roles. Verify the assigned ranges and a synthetic check.
Supplying inline and shared lists together prevents startup. For rollback,
stop both roles, restore the original settings and compatible binary, remove
both policy drop-ins, reload systemd and restart both roles.

Systemd snapshots credentials at startup. Coordinate both restarts after
changing the outer limits. A running worker retains its previous snapshot.
Routine page assignments and monitor edits in Management need no restart.

### Assigning networks

Use only authorized networks with matching external egress restrictions. Prefer
one address per rule where possible. Every address in an assigned subnet is
available to that page's editors. Rules in one zone share a single limit.
Reserve enough worker capacity for the sum of zone limits plus static probes.
TCP and ping use pinned IPs, with port zero for ping. DNS A uses the resolver
address on port 53 and a fixed query name in Host. HTTP and HTTPS use the
specified hostname, port and path with no redirects and a 2xx success range.

1. As an administrator, open **Status pages → Services & address** on a named
   page. Choose a monitoring network, reserve a check count and select the
   allowed destinations. Narrow the ranges to an IP or a subnet as appropriate.
2. Save the page. Other pages can use the remaining capacity. Existing whole-zone
   assignments reserve all slots until narrowed. Paused checks count too.
3. Give the relevant user or group the editor role on this page. In **Page
   monitors**, editors can create, edit, duplicate or delete checks without
   administrator review. Checks start paused and unlisted. Use the public label
   and group to opt into listing, then review the page before publication.
4. To change the assigned range, first move or remove any checks that would fall
   outside it. A destination change starts a new measurement history.

Changing the installation boundary still requires operator configuration.
The default page and imported shared services use the separate static registry.
Keep the publisher control directory private. It contains address pins and page
rules. Upgrade compatible roles together in isolation before enabling the feature.

### Moving a paused Kuma check

After confirming a backup and the page's network assignment, sign in as an
administrator. Open **Status pages → Page monitors → Paused Kuma imports**
on the intended imported page. Select a check and choose **Review import**.
Verify the destination against the private inventory and later corrections.
The original review draft contains no addresses. Older imports also lack page
and check type metadata and require manual confirmation of both. New imports
retain that metadata and restrict the destination page and protocol family.

**Move paused check** replaces the unconfigured placeholder in a single
revision. It keeps its current name, interval and failure threshold. The new
monitor gets a fresh ID without historical readings, remains paused, and has
no public listing. The owning page's editors can now see its name and target
and can manage the check independently. Review any differences in timeouts,
DNS questions, TLS and redirect behavior before enabling. Active, configured,
listed, event-linked or Home-visible records are excluded. This operation
does not convert shared services or migrate credentials.

### Isolated TCP dispatch test

From the repository root in an unprivileged Debian development environment,
run `bash deploy/test-page-dispatch.sh` separately from the sandbox wrapper.
It requires iproute2 and unprivileged user and network namespaces. The test
builds with the race detector, creates two synthetic listeners on an isolated
loopback interface and exercises 32 checks across three rounds. After the first
round it removes one page from control and verifies its connections stop and
its in-memory history is removed while the second page keeps working.

## Private staging import

For a separate offline destination review on the inventory host, run

```sh
python3 prepare_kuma.py INVENTORY NEW_PRIVATE_DIRECTORY --scope 1:10 --scope 2:20 --hold 90 --destinations APPROVED_DRAFT_SHA256
```

Use the same scopes and explicit holds as the staging import. The digest binds
the regenerated label draft, which omits destinations. Verify the source
inventory independently. Local TSV checksums detect accidental changes but
do not establish trust. Compare the candidate IDs to the approved staging
selection. Keep destinations.json private and separate from preview files.
It is a worksheet only. Confirm ownership, IP pins, ports, request paths,
accepted codes, redirects, DNS resolver and timing before creating any targets.

Build `./cmd/tianshi-stage` for the guest and verify its checksum before installing it.
Keep the selected review JSON root-only. Each scope pair maps a selected page ID
to its monitor root ID. Use the private offline review to check group totals
and identify extra check IDs to hold. Example with synthetic IDs only

```sh
runuser -u tianshi-core -- /usr/local/bin/tianshi-stage -scope 1:10,2:20 -hold 90 < /private/draft.json
```

The root shell opens the file. The tool uses peer access to tianshi_staging on
/run/postgresql. Compare the dry-run totals with the reviewed scope. Stop on
any discrepancy. Before a write, verify an encrypted rollback backup and obtain
approval. Repeat the command with `-apply REVISION-DIGEST` before the redirect,
using the exact token printed for that proposed configuration. A revision
change requires a fresh review. The save records staging-kuma-import in audit.

Pages start disabled without listings. Checks are paused, hidden from Home
and unpublished. Placeholder URLs are unusable. Review destinations, timing,
permissions and public labels separately before enabling anything. For rollback
use the pre-import staging backup after accounting for later edits.

## Synthetic cadence rehearsal

Run `go test -count=1 -race -v . -run '^TestStagingTiming$' -args -pgbin "$PGBIN"` as an unprivileged user with PostgreSQL 17 tools. The opt-in test takes about 90 seconds. It starts an isolated socket-only database, seeds a full handoff, runs 256 synthetic four-second checks on 52 slots with mixed 30 and 60 second policies, and checks publication deadlines and sample intervals. It uses no external endpoints, provider credentials or existing database. This measures a single feed and synthetic checks. Multi-page traffic, network failures and real provider load require separate review.

See the [Home and Status cutover rehearsal](CUTOVER.md) for separate acceptance checks and rollback steps.

## Encrypted recovery rehearsal

Install PostgreSQL 17 client tools and Debian age. Run `bash deploy/test_backup.sh` as a non-root sandbox user with PostgreSQL 17 and age on PATH. The test creates temporary keys, stops the disposable source cluster and times recovery into a newly initialized peer-only cluster. The full sandbox separately checks the actual schema and runtime role boundaries.

1. On a separate trusted recovery system use `age-keygen -o recovery.key` and `age-keygen -y recovery.key > backup.recipient`. Escrow the identity securely. Only the public recipient goes on the source as root-owned /etc/tianshi-backup.recipient. Verify its contents independently.
2. The optional service template assumes a dedicated mounted destination at /mnt/tianshi-backup, a local tianshi database and peer access for tianshi-migrate as owner. Adapt the database and peer mapping before use. The root service reads /etc/tianshi and drops to the migration user for pg_dump. Keep settings files regular, self-contained and stable during backup. Preserve package versions, peer mappings, role definitions without passwords, database CONNECT restrictions, external certificates, systemd overrides and proxy settings separately in secure storage.
3. After approval install backup.sh under /usr/local/lib/tianshi and both backup units under /etc/systemd/system as root-owned files. Run `systemctl daemon-reload`, `systemctl start tianshi-backup.service` and verify a restore before enabling `systemctl enable --now tianshi-backup.timer`. Alert independently on failed jobs and missing daily bundles. Retain protected snapshots on the destination and check capacity. Same-host storage leaves host loss uncovered. No pruning or remote transfer is automatic.
4. On a fresh isolated guest block egress and leave all workers stopped. Verify bundle provenance against trusted storage records. Encryption alone does not authenticate the sender. Recreate original owner and runtime roles with matching names, peer mappings and no elevated runtime privileges. Use a disposable recovery database administrator via local peer authentication. Use private encrypted scratch storage for TMPDIR and the new settings directory. Run from the checkout with paths adjusted.

```bash
time bash deploy/restore.sh /run/postgresql rehearsal_one /private/recovered-settings /private/recovery.key /mnt/recovery/BUNDLE
```

5. Record elapsed time and the restored revision. Database object ownership and grants come from the dump. Reapply database-level CONNECT restrictions, check positive and negative role access, compare audit and history counts and reconcile queued deliveries before any restart. Review the extracted JSON offline, repoint to the isolated database, replace all destinations and secrets with synthetic ones and install reviewed settings root-only with mode 0600. Validate with the matching binary. Failed attempts can leave a private directory or empty database. Use fresh names and dispose of the recovery guest securely. Production restoration requires separate approval.

## Sign-in and notification checks

Core limits each client to eight pending logins and twelve starts per minute. IPv6 clients share a /64 bucket. A shared NAT can hit this limit. Distributed traffic can still exhaust the global 512 pending slots. At the trusted edge use the following in the NGINX http context, then add `limit_req zone=tianshi_login burst=8 nodelay;` and `limit_req_status 429;` to the Management proxy location. Preserve all mTLS directives. Check existing inherited limits before adding location limits.

```nginx
map $uri $tianshi_login_key {
    default "";
    /auth/login $binary_remote_addr;
}
limit_req_zone $tianshi_login_key zone=tianshi_login:10m rate=12r/m;
```

Verify that $remote_addr represents the client, especially behind a CDN. Only trust explicitly configured upstream proxies and always overwrite X-Real-IP. Test two distinct clients. Confirm the second can sign in while the first receives 429.

Expired drafts stay in the original tab until discarded or reloaded. Resume requires the original identity, matching permissions and a new CSRF token. A changed revision requires copying the draft and reloading. A core key rotation can prevent resume.

Private Discord notifications use the name at queue time. Earlier pending rows fall back to the ID. Generic private webhooks keep service IDs. Page routes use only the current approved public label and skip stale labels.

Discord embeds show red Down or green Recovered, the routed name and the original observation time in both local and relative formats. The Tianshi · Uptime footer distinguishes these from independent watcher warnings. Mentions are disabled. The embed omits endpoints, error details and measurements. Test both transitions with synthetic data before enabling a real route.

These are unverified templates. Do not copy them onto a live host. The test suite uses a disposable database and synthetic identities. It never needs a real registry, webhook, token or issuer.

## First verification

From a development checkout of your candidate revision, run `bash deploy/check-sandbox.sh` as a non-root user. Set PGBIN to the PostgreSQL 17 binary directory and PYTHON to the Playwright interpreter if necessary. The script installs locked frontend dependencies inside this checkout, builds all three frontends, compiles the command, runs vet, race and browser suites, and requires explicit passes from the database and editor tests. It lists Go formatting differences without rewriting the checkout. See [REVIEW.md](../REVIEW.md) for individual commands.

Check the complete Git diff before changing the sandbox. Never assume a previous checkout was fully pushed. The script does not install units, configure services or perform a production migration.

### Windows checkout with Debian WSL2

Use Windows for source edits and Git operations. Install Go 1.27 or newer, Node.js 22 or newer with npm, GCC, PostgreSQL 17 binaries and Chromium in Debian. Debian 13 provides Go 1.27 through its backports repository. A Playwright virtual environment can live at `~/.local/opt/tianshi/playwright`. Run the test runner as your normal Debian user. Each PostgreSQL test creates and shuts down its own Unix socket cluster, so only the runnable PostgreSQL binaries and runtime libraries are required.

Keep the settings in a Debian-native file such as `~/.config/tianshi/sandbox.env`. Adapt these values to the local tool installation. Keep the Go, npm and pip caches at their Debian home defaults and keep temporary data in Debian's `/tmp`.

```bash
export PGBIN=/usr/lib/postgresql/17/bin
export PYTHON="$HOME/.local/opt/tianshi/playwright/bin/python"
export GIT=git.exe
export GOFLAGS=-buildvcs=false
export TMPDIR=/tmp
```

Add any user-local tool directories to `PATH` in that file. If PostgreSQL is unpacked instead of installed system-wide, set PGBIN and LD_LIBRARY_PATH to the unpacked binary and library locations. GIT can also be the full WSL path to the Windows executable. GOFLAGS disables build metadata that would otherwise make Go invoke Linux Git.

From PowerShell in the existing checkout run the full suite with:

```powershell
wsl -d Debian -- bash -lc 'cd /mnt/e/Projects/NSX-Tianshi && source ~/.config/tianshi/sandbox.env && bash deploy/check-sandbox.sh'
```

For frontend work, run `(cd frontend && npm ci --ignore-scripts && npm run build)` in Debian after loading the same settings. Then run `"$PYTHON" frontend/preview_local.py` from the repository root for the synthetic Home, Management and Status preview.

## First staging gate — independent warning and recovery

1. On a separate host with a synced clock, schedule the external check below every minute. Use a fixed staging URL and a synthetic canary. Route nonzero exits, timeouts and missed runs to a notification service independent of Tianshi and its Discord sender. Require two consecutive failures to open an incident and one healthy result to clear it. Use a separate heartbeat watchdog for a stopped scheduler.
2. Verify a baseline success. Force a failed run and a missed run, then confirm the intended recipient receives an independent warning and recovery. Stop here until delivery works.
3. Stop only the staging publisher. Keep the public listener serving its last snapshot. The checker must reject a snapshot aged 120 seconds even with HTTP 200 and a healthy-looking canary. Confirm the warning arrives after the second failed check. Restart the publisher, wait for renewed probe approval and a fresh healthy sample, and confirm the recovery message. Keep the independent check running.
4. Verify Pocket ID, read-only Proxmox and then a dedicated Discord test destination. For the Discord drill, block only the staging sender's delivery path for ten minutes. Trigger a confirmed synthetic outage and recovery during the block. Restore delivery and allow the next retry deadline to pass. Confirm the outage arrives before recovery. Record sample times, receipt times, retry delays, rate limits and duplicates privately. Measure backlog delivery separately from ingestion.
5. Add AdGuard only if requested. Keep Kuma retired. Require separate production approval after reviewing the evidence.

## Separate Management and Status hosts

Use the configured Management host as the NGINX virtual host and preserve its Host header at core. Connect to core over a private route with server certificate verification and a dedicated proxy client certificate. Set X-Real-IP to the verified client address. Avoid logging OIDC callback queries. Home uses a separate internal HTTPS hostname with the same protected core connection. If the Home hostname is internal, use a certificate trusted by its clients.

Use the dedicated Status process as the upstream for public domains. An additional status domain maps exactly four paths to one configured slug, as shown below. Return 404 for other paths on that domain so a visitor cannot select a different site's feed. The default status domain maps the same four paths to the upstream root. Register the DNS record and certificate for each domain separately, and test that each host serves only its intended page and feed.

| Public path | Upstream path for an additional page |
| --- | --- |
| `/` | `/status/example/` |
| `/app.js` | `/status/example/app.js` |
| `/app.css` | `/status/example/app.css` |
| `/status.json` | `/status/example/status.json` |

## Service layout

Build with Go 1.27 or newer using `go build -o tianshi ./cmd/tianshi`. The template expects the binary at /usr/local/bin/tianshi. Use a separate unprivileged user and group named tianshi-ROLE per instance. The template and each instance's role.conf belong together. Dropping the instance directories loses restrictions. Verify effective properties in the sandbox before trialling any network access.

| Instance | Inputs | Outputs |
| --- | --- | --- |
| migrate | Owner role over local PostgreSQL socket | Schema v4, one shot |
| core | Restricted application role, Home and Management assets, proxy credentials, Pocket ID | Private HTTPS, revisioned edits, widget cache |
| monitor | Operator-approved targets only | Private measurements.json, no database |
| publisher | Measurements and restricted database role | History, alert queue and sanitised status.json |
| notify | Outbox-only role and one approved HTTPS webhook | Delivery and retry state |
| status | Read-only status assets and feed | Loopback HTTP for a local TLS proxy, no database |

Stage each frontend/dist subdirectory under /usr/share/tianshi with its original name. Restrict each reader to its own assets. Pre-create distinct directories with setgid permissions 2750. Use publisher as owner of /var/lib/tianshi/control with monitor as reader group (2750). Use monitor as owner of /var/lib/tianshi/measurements with publisher as reader group. Use publisher as owner of /var/lib/tianshi/feed with status as reader group. Files are replaced atomically with mode 0640. Restrict parent traversal. Do not share any of these directories with a web document root. Use read-only mounts for consumers. Validate all modes and mount restrictions from each service account.

## Private settings

Each instance reads only its own root-managed /etc/tianshi/ROLE.json via systemd LoadCredential. Never place real values in Git. These field names match cmd/tianshi/main.go. All database consumers need Socket (absolute Unix socket directory), Database and Role. Configure peer mappings and disable PostgreSQL TCP. Disable any service that lacks its approvals.

- **core** needs Listen (literal IP and port), Access with Origin, Issuer, ClientID, ClientSecret, AdminGroups and/or Subjects, Allowed and Proxies as described in [private access](../access/README.md). Provide a dedicated proxy client CA in proxy-ca.pem and the core server certificate and private key in core.pem and core.key. NGINX must present a client certificate, verify the upstream, preserve Host and replace X-Real-IP. The new core command requires TLS 1.3 and a client certificate. Test compatibility before changing existing routes. Optional Cluster fields are Origin, Credential and ExpectedNodes. Use the system trust store. Never send live credentials during tests.
- **status** needs Listen on loopback. A remote proxy needs a separately reviewed transport or a local ingress proxy. Never expose the private origin through the public host.
- **External check** on an independent host with a synced clock. Run `timeout 15s python3 deploy/check_status.py https://status.example.org/status.json Public Website` every minute with a trusted, fixed URL and the exact group and public service label. Alert through an independent channel after two consecutive nonzero exits or missed runs. A duplicate, absent, unknown or unhealthy canary fails even on a freshly published page. Test this with synthetic data before using real labels.
- **Other probes** are opt-in entries in the same private registry. For TCP use URL `tcp://192.0.2.1:443` and Address `192.0.2.1:443`. This opens and closes a connection without sending data. Avoid fragile database ports. For DNS use URL `dns://_health.example.org:53` and Address `192.0.2.2:53`. This checks for a TXT answer from that approved DNS server over UDP or TCP. For TLS use URL `tls://health.example.org:443` and Address `192.0.2.1:443`. This checks a trusted chain and hostname with more than 14 days remaining on the leaf. Use a separate label such as Certificate validity because near expiry counts as a failed check. These documentation addresses are placeholders.
- **monitor** needs Threshold, Parallelism (1–52) and Targets. Use at most five targets per slot and 256 total. For 167 checks use at least 34 slots. Verify LXC resources, egress limits and target load in staging before increasing concurrency. Each entry has ID, URL and Address. ID is the stable service ID. Address is a literal pinned IP and port. The port must match the URL. No user credentials or query strings. HTTP and HTTPS GET checks default to 2xx without following redirects. Use HTTPS wherever possible. Select explicit low-impact health endpoints. Do not generate this list from dashboard URLs. The registry protects against editing the dashboard to redirect checks. It cannot replace independent egress filtering or approval of each IP, port and path.
- **notify** needs Webhook (HTTPS), Endpoint (literal IP and port) and Token. Only send to a trusted receiver approved for internal service IDs. The payload contains service, checked and down. Deduplicate by service and checked. Protect the Bearer token and suppress request logging. No provider is configured by default.
- **Discord** is an alternative for one installation-wide private channel. In the notify systemd settings credential, omit Webhook, set DiscordWebhookID to the numeric webhook ID as a string and Token to the secret after the ID in the Discord webhook URL. Pin Endpoint to an approved discord.com IP on port 443 and maintain that pin as addresses change. Never commit the URL or token. All outage and recovery alerts share this destination and include the internal service ID and check time. Do not use this channel for tenant-specific notifications. Verify delivery in a test channel before enabling production alerts.
- **Page alerts** require schema v3. Stop all older workers first, back up the database, run the migration, apply grants and restart matching versions together. In Management → Status pages → Discord copy the stable page ID. Add a PageDiscord array to the private notify credential alongside the installation destination. Each entry has SiteID, DiscordWebhookID, Token and Endpoint using the same pinning rules. Use a distinct webhook per page and a dedicated private destination. Restart notify before enabling the toggle. Test only with synthetic outages. A missing route retries without falling back to another channel. Disabling a page or changing a public label invalidates queued messages at the next delivery check. A request already in flight cannot be recalled.
- Page channels receive their published labels only. Page-wide maintenance suppresses that page's transitions. Only administrator-managed default maintenance can silence private alerts. Alert state, ordering and retries are separate per page and service. One sender waits two seconds when idle and 500 ms after each claim. Provider latency and cooldowns add to this delay. Measure delivery separately from database replay. Inspect exhausted retries in Monitors.

Synthetic registry format for review only. The reserved address is illustrative and should not be contacted.

```json
{"Threshold":3,"Parallelism":2,"Targets":[{"ID":"sample","URL":"https://health.invalid/ready","Address":"192.0.2.1:443"}]}
```

## Operator probe policies

Only the private monitor settings can opt into these policies. Each key must match one registered target. The following fragment uses documentation addresses. Approve the resolver, paths and endpoints individually.

```json
{
  "Threshold": 2, "Parallelism": 2,
  "Targets": [
    {"ID":"dns-check","URL":"dns://example.invalid:53","Address":"192.0.2.2:53"},
    {"ID":"web-check","URL":"https://example.invalid/health","Address":"192.0.2.1:443"}
  ],
  "ProbePolicies": {
    "dns-check":{"DNSRecord":"A"},
    "web-check":{"HTTPStatuses":[200,204],"RedirectPath":"/ready","TimeoutMS":10000}
  }
}
```

- DNS defaults to TXT. A requires an IPv4 answer for the requested name or a bounded alias chain in the same response. UDP truncation retries over TCP against the same pinned resolver. No returned address becomes a probe target.
- HTTPStatuses replaces the 2xx default with 1–32 exact codes between 200 and 599. Only approve responses that demonstrate availability. An explicit redirect code can be checked without following it. RedirectPath permits a single 301, 302, 303, 307 or 308 to that exact path on the same origin. The fixed path shares the original deadline and IP pin. Do not copy disabled TLS verification from a legacy monitor.
- TimeoutMS accepts 1000–48000 milliseconds or zero for the five-second default. ICMP keeps its fixed deadline. Budget one slot per timeout over five seconds plus one per five remaining checks. For deadlines over 25 seconds set a 60-second interval in Management before activation. Incompatible cadence or insufficient remaining publisher approval yields Unknown, which does not trigger an outage notification. A slow check following a fast one may also cross the 90-second freshness boundary. Rehearse target-specific behavior before approval.

## Home integrations

In Management → All services → Edit, enable Show on Home and Show API statistics. Copy the service ID into an entry in the private core credential's Integrations array. Use one entry per service, up to 16. The following example uses placeholders.

```json
{"Integrations":[{"ServiceID":"dns","Provider":"adguard","Origin":"https://dns.example.invalid","Endpoint":"192.0.2.1:443","Username":"example","Secret":"replace-in-private-credential"}]}
```

Approve each HTTPS origin and literal IP with matching port separately. Require a trusted certificate and restrict outbound traffic. Core polls visible cards once a minute with a six-second budget, fixed paths, no redirects and an 8 MiB response limit. Leave Integrations empty by default. Enable only reviewed providers with dedicated read-only accounts. A token capable of changing services gives core that authority even when this adapter only reads statistics. Omit providers without an acceptable credential scope. Anyone allowed on Home can see the selected aggregates. Failed polls show unavailable. The service link never selects a polling destination.

| Provider | Private credential and API | Card |
| --- | --- | --- |
| adguard | Username and Secret for AdGuard Home | DNS queries and filtering |
| pihole | Pi-hole v6 application password in Secret | Queries and blocking |
| truenas | REST v2 bearer key | Pool health and usage when supplied |
| jellyfin | API key | Streams, sessions and available library totals |
| plex | Plex token | Streams and reported bandwidth |
| portainer | API key and numeric Environment ID | Running and inactive Docker containers |
| sonarr, radarr | v3 API key | Library, missing and available queue counts |
| qbittorrent | Web API v2 Username and Secret | Torrents and transfer rates |
| homeassistant | Bearer token | Entities and enabled automations |

Use Secret for keys and tokens. The Proxmox toolbar widget reads cluster totals from Cluster settings when enabled in Management → Widgets → Home. Leave the cluster card option off for toolbar placement. For optional individual host readings, enable API statistics on the chosen service and configure a proxmox integration with Node set to the exact approved node name and Secret set to the read-only token ID and value joined by an equals sign. This polls only the selected node and works independently of the cluster toolbar.

### Uptime on Tianshi Home

Enable Include in Home uptime and outage alerts per service. The private Home route `GET /api/uptime` excludes hidden groups, paused services and unlisted cards. The same source allowlist applies to the directory and this endpoint. A reading expires after 90 seconds. The up, down, degraded and unknown counts describe current states. outages contains down service names. uptime24h is the percentage of successful known samples in the preceding 24 hours, or null without samples. Home refreshes every 30 seconds. Dismissal lasts until reload, a change in the outage list or observed recovery.

## PostgreSQL review

Run migration once under the schema owner against a disposable database first. Check empty, v1, v2, v3, repeated v4 and unsupported-version cases. Never grant ownership to runtime roles. Use [the existing core grants](../store/README.md). Additional proposed grants for dedicated, precreated roles follow. Verify both positive and negative permission tests under peer authentication. No grants are executed automatically.

```sql
GRANT SELECT ON tianshi.observations TO tianshi_app;
GRANT SELECT (attempts) ON tianshi.outbox TO tianshi_app;
GRANT USAGE ON SCHEMA tianshi TO tianshi_publisher, tianshi_notify;
GRANT SELECT ON tianshi.config TO tianshi_publisher;
GRANT SELECT, INSERT, DELETE ON tianshi.observations TO tianshi_publisher;
GRANT SELECT, INSERT, UPDATE ON tianshi.alert_state TO tianshi_publisher;
GRANT INSERT ON tianshi.outbox TO tianshi_publisher;
GRANT SELECT ON tianshi.public_routes TO tianshi_notify;
GRANT SELECT, DELETE, UPDATE (attempts, retry_at) ON tianshi.outbox TO tianshi_notify;
```

The publisher can currently read the whole configuration document, including private URLs. Review a narrower projection before production. Neither monitor nor status should be mapped to any role. Verify that notify cannot read configuration, history or audit data. Run only one publisher and one notifier. Keep production credentials and test credentials separate.

## Behaviour and failure checks

1. The monitor defaults to 30 seconds with a five-second timeout. Administrators can select 30 or 60 seconds and one to five consecutive failures in Management → Monitors. Zero values inherit the worker defaults. These are scheduled checks, with no immediate retry. A successful check restores up, unknown clears the failure streak, and a policy change starts a fresh streak. The publisher sends policy only for registered workers to consume at the next scheduled check. Deploy the matching worker, publisher, Core and Management assets together before saving any overrides. Old workers can ignore timing overrides. For rollback, reset overrides to defaults first. At most five targets per parallel slot are accepted to leave scheduling headroom. It exports up to 120 readings per service every five seconds. That covers approximately one hour at 30 seconds or two hours at 60 seconds. The handoff accepts up to 30,720 samples and 8 MiB. Upgrade the publisher before enabling the larger worker export. A new monitor clears the handoff. Graceful shutdown removes the file. A crash leaves the last file until freshness expiry.
2. The publisher reads every 30 seconds. Missing or invalid input yields unknown live states. A sample expires after 90 seconds. An unavailable database stops fresh publication. The browser expires the whole snapshot at 120 seconds. Exercise all three failures separately.
3. PostgreSQL deduplicates by service and timestamp. History retains approximately 31 days. The report shows 30 UTC days. A daily percentage is the floored successful fraction of observed checks. Degraded and down count against it. Unknown and missing periods have no weight. Maintenance remains visible. Latency includes failed attempts. This metric cannot establish time-based availability. Test UTC boundaries, incomplete days, delayed checks, retention cost and report query time at expected load.
4. Alerts use the latest confirmed up or down state. Unknown and degraded do not transition it. Maintenance suppresses transitions until the next eligible observation. An outage persisting after maintenance can then alert. The notifier claims one event at a time, backs off from 30 seconds to a maximum of 15 minutes and retains failures for review after 24 hours from the sample or 101 attempts. Before upgrading, reconcile any five-attempt rows less than a day old with already delivered recoveries. These rows become eligible again. A crash after delivery can cause duplicates. Review dead-letter retention, retry ordering and provider-specific payloads.
5. The publisher processes recorded observations less than an hour old in sample order. Replay can generate delayed alerts with original timestamps. The 90-second control expiry still stops probes when the publisher cannot renew approval. Subsequent samples are unknown. A monitor restart or a full buffer can lose observations. Keep an independent checker on another host. Test restart, delayed handoffs, duplicate records and queue recovery. Reconcile recovered observations against the original sample timestamps. Never infer successful service from missing data.

## Event retention and schema v4

Before migration verify a recoverable backup, stop writers and check that the audit action constraint still has its original name audit_action_check. The migration replaces that constraint in a transaction and validates the existing rows. Allow time for the table lock. Keep existing grants. Start matching binaries only after success.

Review closed events monthly and before reaching 100 per page or 500 overall. Preserve any history required by your retention policy privately. In Incidents & maintenance an administrator can confirm Delete event. The change takes effect on the next publication. Removing active maintenance can resume alerts. Deletion records event.delete with the event ID, revision, actor and timestamp in the same transaction. No scheduled deletion runs. Existing events remain editable above the caps. The shared 4 MiB document limit can still be reached earlier through images or long text.

## Staging acceptance record

Keep evidence private and record the revision, time and result of each exercise. Use synthetic targets and test channels.

- Verify new group claims with an isolated account and check the permitted pages. Remove its group in Pocket ID, verify the existing session stops by the five-minute deadline and check that signing in again does not restore access. Test a Tianshi grant revocation separately for immediate denial.
- Check effective NGINX configuration and client-IP overwrite. Test that missing client credentials fail against the upstream, upstream trust verification is enabled, anonymous branding serves only intended fields and anonymous management data is denied. Ensure Home and the private APIs are absent from public Status.
- Inspect effective NoNewPrivileges, ProtectControlGroups, ProtectKernelTunables and role-specific restrictions with systemctl show after all container overrides. Verify approved network destinations and ICMP results independently.
- Isolate only the staging notifier from Discord for ten minutes. Cause a confirmed outage and recovery during the interruption. Restore connectivity and record arrival order, sample timestamps, duplicates and delivery delay for each channel. Keep the publisher running for this exercise.
- Send a periodic heartbeat from the independent watcher to a separately hosted receiver with its own alert path. Suppress that heartbeat and confirm missed and restored notifications. A timer on the watcher cannot detect loss of its own host.

## Rollback rehearsal

Preserve the previous package, configuration, isolated database backup and routing state privately. Verify a restore in a fresh guest before rollout. Stop delivery and ingestion during rollback. Restore routing to the previously verified service. Reconcile queued alerts and configuration writes before restoring data. There is no automated downgrade. A v1 binary can silently drop new fields when saving configuration, so avoid running mixed versions. Finish the [release checklist](../REVIEW.md) and obtain independent review before any migration.

### Optional ICMP and Discord cooldowns

For a single approved ICMP target set URL to `icmp://192.0.2.1:0` and Address to `192.0.2.1:0`. Use brackets around IPv6 literals. Zero is a configuration marker. The monitor runs /usr/bin/ping from iputils once per check with a numeric address, no name resolution and a two-second reply timeout. Keep the systemd capability set empty. Verify unprivileged ping sockets for the monitor group and enforce destination restrictions outside the guest. Missing execution permission or tooling yields unknown. No live ICMP checks are part of the test suite.

Discord HTTP 429 responses defer delivery without consuming a failure attempt. The longest supplied delay is rounded up to seconds, capped at a day, with a 30-second fallback. Global limits pause all routes. Already queued delays persist in PostgreSQL. A restart loses the in-memory cooldown for newly arriving messages. Monitors shows aggregate pending and exhausted counts.
