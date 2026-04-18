#!/usr/bin/env bash
# Reproduce benchmark and coverage numbers for KiteKV (run from repo root).
set -euo pipefail
cd "$(dirname "$0")/.."

echo "=== Unit + integration tests (race) ==="
go test -race -count=1 ./...

echo ""
echo "=== Benchmarks (in-memory store + RESP + TCP loopback) ==="
go test -run='^$' -bench=. -benchmem -benchtime=300ms -count=1 \
  ./internal/store/... \
  ./internal/protocol/... \
  ./test/integration/...

echo ""
echo "=== Statement coverage (integration driving ./internal/...) ==="
go test ./test/integration -count=1 -timeout=120s \
  -coverprofile=coverage.integration.out \
  -coverpkg=./internal/...
go tool cover -func=coverage.integration.out | grep 'total:' || true
echo "HTML report: go tool cover -html=coverage.integration.out"
