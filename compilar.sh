#!/bin/sh
# Genera los dos ejecutables en dist/. Necesita Go 1.27 o superior.
set -e
cd "$(dirname "$0")"
LD="-s -w -X main.version=${VERSION:-desarrollo}"
export CGO_ENABLED=0 GOARCH=amd64
GOOS=linux go build -trimpath -ldflags "$LD" -o dist/ultron-airdrop-cache-linux .
GOOS=windows go build -trimpath -ldflags "$LD -H windowsgui" -o dist/ultron-airdrop-cache-windows.exe .
ls -lh dist
