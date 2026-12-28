#!/usr/bin/env bash
# Run in a disposable, unprivileged worktree. No live targets or credentials.
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ $(id -u) == 0 ]]; then
  echo "Use an unprivileged sandbox account." >&2
  exit 1
fi
PGBIN=${PGBIN:-/usr/lib/postgresql/17/bin}
PYTHON=${PYTHON:-$(command -v python3)}
git rev-parse HEAD
git status --short
go version
"$PGBIN/postgres" --version
"$PYTHON" -c 'from playwright.sync_api import sync_playwright'
/usr/bin/chromium --version
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
(cd frontend && npm ci --ignore-scripts && npm run build)
go build -o "$scratch/tianshi" ./cmd/tianshi
"$PYTHON" -B deploy/test_status.py
go vet ./...
go test -count=1 -race ./...
go test -count=10 -race -run '^TestCollector' .
"$PYTHON" frontend/test_build.py
"$PYTHON" test_preview.py
for suite in store:TestPostgres access:TestBrowserStore; do
  pkg=${suite%:*}
  name=${suite#*:}
  flags=(-pgbin "$PGBIN")
  if [[ $pkg == access ]]; then flags+=(-browserpython "$PYTHON"); fi
  go test -count=1 -race -v "./$pkg" -run "^$name$" -args "${flags[@]}" | tee "$scratch/$pkg.log"
  grep -q "^--- PASS: $name " "$scratch/$pkg.log"
done
git diff --check
gofmt -l cmd monitoring*.go probes.go pipeline*.go publish.go store access/gate.go
