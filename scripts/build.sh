#!/usr/bin/env bash
# Builds the release binary into dist/ (macOS arm64 only for now).
set -euo pipefail

cd "$(dirname "$0")/.."

APP="${APP:-makkas}"
VERSION="$(git describe --tags --always --dirty)"

# Frontend first: the Go build embeds whatever public/build holds at compile time.
npm ci
npm run build

GOOS=darwin GOARCH=arm64 go build -tags desktop -trimpath \
    -ldflags "-s -w -X main.appName=${APP} -X app/commands.BuildVersion=${VERSION}" \
    -o "dist/${APP}" .

echo "Built dist/${APP} (${VERSION})"
