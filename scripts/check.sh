#!/usr/bin/env bash
# Parchment's full check. Everything here must pass before a change is done.
set -euo pipefail
cd "$(dirname "$0")/.."
unformatted="$(gofmt -l cmd internal)"
if [[ -n "$unformatted" ]]; then
  printf 'gofmt needed (run: gofmt -w cmd internal):\n%s\n' "$unformatted"; exit 1
fi
go vet ./...
go build ./...        # compiles every package, including cmd/parchment, without writing a binary
go test -race ./...
