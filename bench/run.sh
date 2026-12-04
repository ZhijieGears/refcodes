#!/usr/bin/env bash
set -euo pipefail
out=$(realpath -m "${1:?output file}")
shift
mkdir -p "$(dirname "$out")"
prev=$(powerprofilesctl get 2>/dev/null || echo none)
restore() { if [ "$prev" != none ]; then powerprofilesctl set "$prev"; fi; }
trap restore EXIT
if [ "$prev" != none ]; then powerprofilesctl set performance; fi
cd bench
bin=$(mktemp -d)
trap 'restore; rm -rf "$bin"' EXIT
go build -o "$bin/footprint" ./footprint
candidates=$(go run ./candidates)
export PARTS
PARTS=$(printf '%s\n' "$@")
{
  echo "# power profile: $(powerprofilesctl get 2>/dev/null || echo unknown) (was $prev)"
  echo "# $(go version); $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | xargs); $(uname -r)"
  echo "# commit $(git rev-parse --short HEAD); $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "# parts: ${*:-all}"
  go test ./compare -run TestCorrectness -v | grep CASES
  go test ./compare -run '^$' -bench . -count 5
  for c in $candidates; do
    "$bin/footprint" "$c" "$@"
  done
} | tee "$out"
