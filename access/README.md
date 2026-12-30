# Private origin integration

## Your access

Permissions separates the signed-in administrator from editable page assignments. The Management client requests the OIDC profile scope for display. It uses preferred_username or name from the verified ID token and falls back to the account ID if both are absent. Review the additional scope with the issuer before rollout. Profile claims never grant access.

The administrator response includes only the current account, its matching server-configured administrator groups and whether it has a direct administrator assignment. Delegated users receive no administrator identity summary. This view does not enumerate the provider directory. A page assignment count of zero is compatible with full server-managed access.

## Artwork audiences

Administrators edit Home, Management and sign-in artwork under Appearance. Home images travel with the network-restricted directory. Management images stay in the administrator configuration. The Management proxy must forward GET and HEAD for `/auth/branding` through the same trusted connection as `/manage/`. This endpoint intentionally works before login. It selects only the separately approved SignIn theme and returns wallpaper, position, dimming, background, logo and favicon. Missing branding falls back to the built-in appearance.

Administrators and editors assigned to a status page can approve its artwork for publication. Each feed uses only its own theme. There is no shared asset catalogue or filename lookup. Upload PNG logos and favicons up to 128 × 128 and 16 KiB, and JPEG wallpapers up to 2560 × 1600 and 384 KiB. Both formats are decoded and re-encoded. The combined request still has a 540 KiB ceiling including base64 and JSON. For large changes, save the wallpaper first, then add icons. All artwork counts toward the 4 MiB configuration limit. Back up the configuration before upgrades and avoid mixed writer versions.

Go 1.27+. Run go test ./... from the repository root. Tests use an ephemeral HTTPS issuer and synthetic identities. No live credentials are needed.

Construct access.New once per process. Mount it as the sole handler on the private origin. Supply distinct home and management file handlers rooted in the corresponding compiled build directories, and directory and inventory handlers. Missing dependencies return 503. The public status handler must run separately with no access to private credentials or assets. Never serve the combined HTML prototype.

Use a dedicated confidential OIDC client. Set the exact HTTPS issuer origin without a trailing slash. Discovery and key, token and authorization endpoints must share that origin. Register the exact private origin plus /auth/callback. Configure an explicit administrator group or subject from this issuer. Do not trust email, usernames, or the first user to log in. Read the secret from protected server credentials. No browser configuration or Git secrets.

Configure narrow client address prefixes. Direct connections require TLS. For reverse proxy use, restrict upstream ingress to the exact proxy peers, preserve the canonical private Host, terminate TLS at the trusted edge and overwrite X-Real-IP with the verified client address. Never copy a caller-supplied forwarding header. Keep callback queries and cookies out of logs. Verify both IP families and every proxy hop before deployment.

Set `Access.HomeOrigin` to a separate HTTPS origin to split Home from Management. `Access.Origin` remains the Management origin and its Pocket ID callback URL is `<Origin>/auth/callback`. Home still requires `Access.Allowed` and serves only Home assets and APIs. Its Management link redirects to the configured Management origin. On that origin, access is limited to exact proxy peers with verified TLS client certificates. Management uses Pocket ID sessions and explicit subject and page permissions for users outside the Home network allowlist. Keep `HomeOrigin` empty to use a single allowlisted origin.

On the Management origin, the compiled `/manage/` shell and its JavaScript and CSS can load before sign-in to show the Pocket ID entry screen. They contain no account data. Configuration, inventory and write APIs still require a valid session and their existing subject, page-role, origin and CSRF checks. Split-origin requests still require the trusted proxy certificate. Pocket ID client policy controls who may sign in. Tianshi independently authorizes access.

### Group-based setup

Set `Access.AdminGroups` to an array of exact administrator group names in the private core credential. For example, use `["example-admins"]` and omit `Subjects` for a group-only installation. Keep every administrator group tightly restricted. Existing Subjects remain full administrators if retained. Set `Access.UseGroups` to true for group grants alongside subject-only administrators. AdminGroups enables group claims automatically.

Allow both administrators and delegated groups in the Pocket ID client policy. Verify the signed ID token supplies a groups array of names. The client requests the groups scope and ignores forwarding headers for identity. Missing membership grants no group rights. Group names are case-sensitive. Check mappings before renaming or reusing a group name.

Sign in as an administrator and choose Permissions → Assign access → Pocket ID group. Enter the exact name, select a page and choose viewer, editor or responder. Repeat per page. Conflicting roles on the same page deny that page. Other pages remain independently assigned. Existing user grants remain separate, even when a subject and a group name match. The verified subject remains the audit identity.

Sessions are process-local. Restart to invalidate all sessions. No bearer tokens are kept. Sign-out invalidates only this app's session. Sessions expire at token expiry or one hour, whichever comes first. With groups enabled the limit is five minutes. Page grants are checked on each protected request. Pocket ID membership changes require a fresh sign-in and can take up to five minutes for an existing session to expire. Restart core to invalidate sessions immediately. The optional configuration editor requires the approved session, exact origin, JSON and a session-bound CSRF header for POST. All other configuration methods except GET are denied. Fresh authentication for sensitive changes is still pending.

Remaining work includes application startup and secret loading, rate limiting, operational audit events, PostgreSQL, actual proxy validation and a controlled Pocket ID sign-in test. No production listener is enabled here.
