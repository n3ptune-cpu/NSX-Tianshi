# NSX-Tianshi

A self-hosted service directory, monitoring project and public status page.

> **Vibe-coded project.** Neptune directs the project and has limited programming experience. AI writes and tests the code. No independent security audit has been completed. Community review and contributions are welcome.

**Development checkpoint. Do not deploy yet.** The repository contains Go packages and three independently built React frontends. It does not yet include a complete production server, monitoring scheduler or deployment installer.

## What works in the sandbox

- Private Home directory with search, group visibility, themes and widget integrations.
- Pocket ID OIDC access controls, IP restrictions, server-side sessions and CSRF checks.
- PostgreSQL configuration storage with revision checks and transactional audit records.
- Management editor for services, groups, appearance, widgets and dated events.
- Public snapshot projection with stale-data handling and a read-only HTTP handler.

Tests use disposable infrastructure and synthetic identities. Live OIDC, proxy rules, firewall boundaries and production credentials have not been verified.

## Development

Use Go 1.27 or newer and Node.js 22 or newer.

```sh
go test -race ./...
cd frontend
npm ci --ignore-scripts
npm run build
python3 test_build.py
```

Browser tests require Python Playwright and Chromium. See [frontend handover](frontend/HANDOVER.md), [access controls](access/README.md) and [database tests](store/README.md). The combined HTML design reference is a prototype only. Never serve it as the public site.

## Contributing

Start with [HANDOVER.md](HANDOVER.md). Include tests and reproduction steps. Use fictional data and keep real service inventories, credentials and logs out of the repository. Report vulnerabilities privately to the maintainer.

Named for the Tianshi of Arknights: Endfield. Unofficial and unaffiliated. Licensed under MIT.
