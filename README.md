# Tianshi

Self-hosted service directory and availability monitor. Early prototype. Do not deploy.

> **Vibe-coded project.** Neptune directs the project and has limited programming experience. AI writes and tests the code. No independent audit has been completed. Community review and contributions are welcome.

Named for the Tianshi of Arknights: Endfield. Unofficial and unaffiliated. Planned licence is MIT.

Open preview.html locally and search the fictional directory. Run `go test ./...` with Go 1.27+ to exercise the feed. Private route guards and OIDC are implemented in access/. See access/README.md for integration limits. No production rollout yet.

## Architecture and review checklist

Target one unprivileged Debian LXC with separate systemd users for core, publisher, worker and notifications. Keep PostgreSQL socket-only with restricted peer authentication. Root compromise still exposes local data.

- Public NGINX host serves only static files and a sanitised snapshot. Never proxy to core. Verify unknown routes fail closed. Require explicit public label approval and expire the entire snapshot in the reader if publishing stops.
- Private directory requires approved source IPs. Trust forwarding headers only from verified proxies. Management also requires Pocket ID OIDC with explicit issuer and subject authorisation on every protected request. Test misrouting, missing claims and identity provider outages.
- Permit only independently approved probe destinations. Verify IPv4, IPv6, same-bridge traffic and tailnet grants separately. Move probes to a separate guest if process-level restrictions cannot be enforced.
- Before reuse verify guest identity, nesting, mounts, listeners, firewall rules, proxy paths, tag grants and backup restoration. Keep deployment evidence private.

## Contributing

Use synthetic fixtures. Include tests, risks and reproduction steps in pull requests. Never publish operator details, credentials or sensitive logs. Enable private vulnerability reporting before public release.

Next review should check label approval, feed expiry and the separation between public and private builds. A second AI review does not constitute a security audit.
