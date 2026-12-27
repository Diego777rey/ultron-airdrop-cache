#!/bin/sh
# Genera los dos ejecutables en dist/. Necesita Go 1.27 o superior.
set -e
cd "$(dirname "$0")"
LD="-s -w -X github.com/Diego777rey/ultron-airdrop-cache/internal/actualizacion.Version=${VERSION:-desarrollo}"
export CGO_ENABLED=0 GOARCH=amd64
GOOS=linux go build -trimpath -ldflags "$LD" -o dist/ultron-airdrop-cache-linux ./cmd/ultron
GOOS=windows go build -trimpath -ldflags "$LD -H windowsgui" -o dist/ultron-airdrop-cache-windows.exe ./cmd/ultron
ls -lh dist
