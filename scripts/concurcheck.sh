#!/usr/bin/env bash
# Runs the tests of charlotte with the race detector, which needs cgo.
set -euo pipefail

export CGO_ENABLED=1

cd "$(dirname "$0")/.."
go test -race -count=1 -timeout 20m ./...
