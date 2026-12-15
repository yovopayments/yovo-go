#!/usr/bin/env bash
# Pre-push gate for yovo-go — mirrors CI (single Go version locally).
set -euo pipefail
cd "$(dirname "$0")/.."

echo "==> go vet"
go vet ./...

echo "==> go test"
go test ./...

echo
echo "[check:push] OK"
