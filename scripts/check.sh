#!/usr/bin/env bash
# Runs the repository-wide format, vet, build, and test checks, exiting
# non-zero on the first failure.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

echo "==> gofmt -l ."
unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
	echo "$unformatted"
	echo "gofmt found unformatted files (run 'gofmt -w .' to fix)" >&2
	exit 1
fi

echo "==> go vet ./..."
go vet ./...

echo "==> go build -o ./bin/vision ./cmd/vision"
go build -o ./bin/vision ./cmd/vision

echo "==> go test ./..."
go test ./...

echo "All checks passed."
