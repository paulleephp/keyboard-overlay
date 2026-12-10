#!/usr/bin/env bash
# Every code check, used by the pre-commit hook and CI:
#   ./scripts/check.sh          # format, vet, staticcheck, line width, tests
#   ./scripts/check.sh --quick  # skip tests (pre-commit)
set -euo pipefail
cd "$(dirname "$0")/.."

MAX_WIDTH=100 # columns, counting a tab as 4 (gofmt has no line limit of its own)

unformatted=$(gofmt -l .)
if [[ -n "$unformatted" ]]; then
  echo "✗ Not formatted (run: gofmt -w .):"
  echo "$unformatted"
  exit 1
fi

go vet ./...
go tool staticcheck ./... # stricter linter; version pinned in go.mod

too_long=$(find . -name '*.go' -not -path './archived/*' -print0 | xargs -0 awk -v max="$MAX_WIDTH" '
  { line = $0; gsub(/\t/, "    ", line) }
  length(line) > max { printf "%s:%d: %d columns\n", FILENAME, FNR, length(line) }')
if [[ -n "$too_long" ]]; then
  echo "✗ Lines over $MAX_WIDTH columns:"
  echo "$too_long"
  exit 1
fi

if [[ "${1:-}" != "--quick" ]]; then
  go test ./...
fi
echo "✓ All checks passed"
