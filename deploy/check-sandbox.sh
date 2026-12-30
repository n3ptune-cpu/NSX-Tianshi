#!/usr/bin/env bash
# Run as an unprivileged user in a development checkout. Use synthetic fixtures.
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ $(id -u) == 0 ]]; then
  echo "Use an unprivileged sandbox account." >&2
  exit 1
fi
PGBIN=${PGBIN:-/usr/lib/postgresql/17/bin}
PYTHON=${PYTHON:-$(command -v python3)}
GIT=${GIT:-git}
export PYTHONDONTWRITEBYTECODE=1
"$GIT" rev-parse HEAD
"$GIT" status --short
go version
node --version
node -e 'if (Number(process.versions.node.split(".")[0]) < 22) throw new Error("Node.js 22 or newer is required")'
"$PGBIN/postgres" --version
"$PYTHON" -c 'from playwright.sync_api import sync_playwright'
chromium --version
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
(cd frontend && npm ci --ignore-scripts && npm run build)
go build -o "$scratch/tianshi" ./cmd/tianshi
"$PYTHON" deploy/test_status.py
"$PYTHON" deploy/test_prepare_home.py
"$PYTHON" deploy/test_prepare_kuma.py
go vet ./...
go test -count=1 -race ./...
go test -count=10 -race -run '^TestCollector' .
"$PYTHON" frontend/test_build.py
"$PYTHON" test_preview.py
for suite in store:TestPostgres access:TestBrowserStore .:TestPipelineRecovery cmd/tianshi-stage:TestStagePostgres; do
  pkg=${suite%:*}
  name=${suite#*:}
  flags=(-pgbin "$PGBIN")
  if [[ $pkg == access ]]; then flags+=(-browserpython "$PYTHON"); fi
  go test -count=1 -race -v "./$pkg" -run "^$name$" -args "${flags[@]}" | tee "$scratch/$name.log"
  grep -q "^--- PASS: $name " "$scratch/$name.log"
done
"$GIT" diff --check
gofmt -l cmd monitoring*.go probes.go pipeline*.go publish.go store access/gate.go
