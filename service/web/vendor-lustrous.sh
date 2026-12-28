#!/usr/bin/env bash
# Reproducibly builds the vendored self-contained ES module bundle of
# @ghchinoy/lustrous-lit (+ lit) embedded into the Go Web SPA at
# service/web/static/lustrous-lit-<version>.bundle.js.
#
# Usage:
#   ./service/web/vendor-lustrous.sh [version]
#   make vendor-lustrous [LUSTROUS_VERSION=0.8.0]
#
# Requires: npm and npx (Node.js)

set -euo pipefail

VERSION="${1:-0.8.0}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT_FILE="${SCRIPT_DIR}/static/lustrous-lit-${VERSION}.bundle.js"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

pushd "${TMP_DIR}" >/dev/null
npm init -y >/dev/null 2>&1
npm install --prefer-online --no-audit --no-fund "@ghchinoy/lustrous-lit@${VERSION}" esbuild >/dev/null

LIT_VERSION="$(node -p "require('./node_modules/lit/package.json').version")"
ESBUILD_VERSION="$(./node_modules/.bin/esbuild --version)"

./node_modules/.bin/esbuild \
  "./node_modules/@ghchinoy/lustrous-lit/dist/index.js" \
  --bundle \
  --format=esm \
  --minify \
  --platform=browser \
  --banner:js="// Vendored @ghchinoy/lustrous-lit@${VERSION} (lit@${LIT_VERSION}) bundled with esbuild@${ESBUILD_VERSION} via service/web/vendor-lustrous.sh" \
  --outfile="${OUT_FILE}"
popd >/dev/null

echo "Wrote ${OUT_FILE} (@ghchinoy/lustrous-lit@${VERSION}, lit@${LIT_VERSION}, esbuild@${ESBUILD_VERSION})"
