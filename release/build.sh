#!/usr/bin/env bash
# Builds linux-amd64-casaos-<version>.tar.gz with the same layout as the upstream release asset
# (upstream: goreleaser). amd64 only; the binary is not UPX-packed (so it is larger).
#
# Local, reproducible build:
#   docker run --rm --platform linux/amd64 -e GOTOOLCHAIN=go1.26.12 -v "$PWD":/src -w /src golang:1 \
#     bash -c 'git config --global --add safe.directory /src && release/build.sh'
# From a clean clone of a release tag this gives the published file byte for byte (CI keeps Go's VCS stamp).
# Output: dist/linux-amd64-casaos-<version>.tar.gz and .sha256
#
# NETWORK: `go generate` (run only when codegen/ is missing) executes oapi-codegen@v1.12.4 via `go run`,
# which needs the Go module proxy. Offline, pre-populate the module cache or provide codegen/ yourself.
# The message-bus client is generated from the pinned api/message_bus/openapi.yaml (no download).
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${VERSION:-$(cat release/VERSION)}"
COMMIT="${COMMIT:-$(git rev-parse HEAD 2>/dev/null || echo unknown)}"
# commit time (not wall clock) keeps the binary and tar mtimes reproducible
SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-$(git log -1 --format=%ct 2>/dev/null || date +%s)}"
DATE="$(date -u -d "@${SOURCE_DATE_EPOCH}" +%Y-%m-%dT%H:%M:%SZ)"
NAME="linux-amd64-casaos-${VERSION}"

[ -d codegen ] || go generate ./main.go

LDFLAGS="-s -w -extldflags '-static' -X main.commit=${COMMIT} -X main.date=${DATE}"

rm -rf dist && mkdir -p "dist/stage"
cp -a build dist/stage/build
mkdir -p dist/stage/build/sysroot/usr/bin

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -tags 'musl netgo osusergo' \
  -ldflags "${LDFLAGS}" -o dist/stage/build/sysroot/usr/bin/casaos .

# files and symlinks only (no directory entries), like the upstream archive
(cd dist/stage && find build \( -type f -o -type l \) -print0 | LC_ALL=C sort -z |
  tar --null --no-recursion --owner=0 --group=0 --numeric-owner \
      --mtime="@${SOURCE_DATE_EPOCH}" -T - -cf - | gzip -9n) > "dist/${NAME}.tar.gz"

(cd dist && sha256sum "${NAME}.tar.gz" > "${NAME}.tar.gz.sha256")
rm -rf dist/stage
ls -l dist
