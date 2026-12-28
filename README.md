# Tianshi

Self-hosted service directory and availability monitor. Early prototype. Do not deploy.

> **Vibe-coded project.** Neptune directs the project and has limited programming experience. AI writes and tests the code. No independent audit has been completed. Community review and contributions are welcome.

Named for the Tianshi of Arknights: Endfield. Unofficial and unaffiliated. Released under the [MIT licence](LICENSE).

## Start here

**Integration review branch.** Read the [review brief](CLAUDE_REVIEW.md) and [runtime guide](deploy/README.md) first. The database migration and runtime configuration require deployment rehearsal. Keep it isolated from production.

- [Development handover and roadmap](HANDOVER.md) records the current checkpoint, outstanding decisions and next implementation steps.
- [Sandbox testing and release checks](REVIEW.md) covers the build, skipped integration tests, review evidence and rollback.
- [Frontend](frontend/HANDOVER.md), [private access](access/README.md) and [database](store/README.md) describe the component contracts.

The approved visual reference is [Tianshi-Groups.html](Tianshi-Groups.html). The application lives in `frontend/` and the Go packages. The standalone `preview.html` is an earlier directory demo. Never deploy either prototype.

## Architecture and review checklist

Target one unprivileged Debian LXC with separate systemd users for core, publisher, worker and notifications. Keep PostgreSQL socket-only with restricted peer authentication. Root compromise still exposes local data.

- Public NGINX host serves only static files and a sanitised snapshot. Never proxy to core. Verify unknown routes fail closed. Require explicit public label approval and expire the entire snapshot in the reader if publishing stops.
- Private directory requires approved source IPs. Trust forwarding headers only from verified proxies. Management also requires Pocket ID OIDC with explicit issuer and subject authorisation on every protected request. Test misrouting, missing claims and identity provider outages.
- Permit only independently approved probe destinations. Verify IPv4, IPv6, same-bridge traffic and tailnet grants separately. Move probes to a separate guest if process-level restrictions cannot be enforced.
- Before reuse verify guest identity, nesting, mounts, listeners, firewall rules, proxy paths, tag grants and backup restoration. Keep deployment evidence private.

## Contributing

Use synthetic fixtures. Include tests, risks and reproduction steps in pull requests. Never publish operator details, credentials or sensitive logs. Enable private vulnerability reporting before public release.

Update the handover after each milestone. A second AI review does not constitute a security audit.
