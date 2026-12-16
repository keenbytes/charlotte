#!/usr/bin/env bash
# Checks the formatting and runs go vet and the tests of charlotte.
set -euo pipefail

cd "$(dirname "$0")/.."

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "files not formatted with gofmt:" >&2
  echo "$unformatted" >&2
  exit 1
fi

go vet ./...
go test -count=1 -timeout 10m ./...
