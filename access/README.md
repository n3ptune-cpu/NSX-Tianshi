# Private origin integration

Go 1.27+. Run go test ./... from the repository root. Tests use an ephemeral HTTPS issuer and synthetic identities. No live credentials are needed.

Construct access.New once per process. Mount it as the sole handler on the private origin. Supply distinct home and management file handlers rooted in the corresponding compiled build directories, and directory and inventory handlers. Missing dependencies return 503. The public status handler must run separately with no access to private credentials or assets. Never serve the combined HTML prototype.

Use a dedicated confidential OIDC client. Set the exact HTTPS issuer origin without a trailing slash. Discovery and key, token and authorization endpoints must share that origin. Register the exact private origin plus /auth/callback. Configure approved subject identifiers from this issuer and client explicitly. Do not trust email, usernames, or the first user to log in. Read the secret from protected server credentials. No browser configuration or Git secrets.

Configure narrow client address prefixes. Direct connections require TLS. For reverse proxy use, restrict upstream ingress to the exact proxy peers, preserve the canonical private Host, terminate TLS at the trusted edge and overwrite X-Real-IP with the verified client address. Never copy a caller-supplied forwarding header. Keep callback queries and cookies out of logs. Verify both IP families and every proxy hop before deployment.

Set `Access.HomeOrigin` to a separate HTTPS origin to split Home from Management. `Access.Origin` remains the Management origin and its Pocket ID callback URL is `<Origin>/auth/callback`. Home still requires `Access.Allowed` and serves only Home assets and APIs. Its Management link redirects to the configured Management origin. On that origin, access is limited to exact proxy peers with verified TLS client certificates. Management uses Pocket ID sessions and explicit subject and page permissions for users outside the Home network allowlist. Keep `HomeOrigin` empty to use a single allowlisted origin.

On the Management origin, the compiled `/manage/` shell and its JavaScript and CSS can load before sign-in to show the Pocket ID entry screen. They contain no account data. Configuration, inventory and write APIs still require a valid session and their existing subject, page-role, origin and CSRF checks. Split-origin requests still require the trusted proxy certificate. Pocket ID may restrict client sign-in with its group policy; Tianshi does not read group claims. It grants administrator status to explicitly configured `sub` values and stores viewer, editor and responder grants per subject and page in Tianshi.

Sessions are process-local. Restart to invalidate all sessions. No bearer tokens are kept. Sign-out invalidates only this app's session. Session life is bounded by the ID token and one hour. The optional configuration editor requires the approved session, exact origin, JSON and a session-bound CSRF header for POST. All other configuration methods except GET are denied. Fresh authentication for sensitive changes is still pending.

Remaining work includes application startup and secret loading, rate limiting, operational audit events, PostgreSQL, actual proxy validation and a controlled Pocket ID sign-in test. No production listener is enabled here.
