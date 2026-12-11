#!/bin/sh
set -eu

if [ "$#" -ne 3 ]; then
  printf 'usage: %s <version> <revision> <source-commit>\n' "$0" >&2
  exit 2
fi

CF_VERSION="$1"
CF_REVISION="$2"
CF_SOURCE_COMMIT="$3"
GOTOOLCHAIN="go1.27.5"
export GOTOOLCHAIN

REPO_DIR="${GITHUB_WORKSPACE:-$(pwd)}"
WORK_DIR="${REPO_DIR}/.cache/cf-build"
PKG_REPO_DIR="${REPO_DIR}/pkg-repo-build"

git config --global --add safe.directory "${REPO_DIR}"

rm -rf "${WORK_DIR}" "${PKG_REPO_DIR}"
mkdir -p "${WORK_DIR}" "${PKG_REPO_DIR}/All" "${REPO_DIR}/dist"

# Build configd (root module) and the builder (its own module) with
# reproducible flags so installed-file hashes reflect source, not the build path
# or VCS stamp.
go build -C "${REPO_DIR}" -trimpath -buildvcs=false -o "${REPO_DIR}/dist/cloudflared-configd" ./cmd/cloudflared-configd
go build -C "${REPO_DIR}/builder" -trimpath -buildvcs=false -o "${REPO_DIR}/dist/cloudflared-builder" .

# Build the patched upstream source before exercising its diagnostics.
"${REPO_DIR}/dist/cloudflared-builder" \
  -version "${CF_VERSION}" \
  -source-commit "${CF_SOURCE_COMMIT}" \
  -revision "${CF_REVISION}" \
  -repo-dir "${REPO_DIR}" \
  -work-dir "${WORK_DIR}" \
  -pkg-repo-dir "${PKG_REPO_DIR}" \
  build

go test -C "${WORK_DIR}/cloudflared" -count=1 -v ./diagnostic/...

# Package the binary only after patched diagnostics pass.
for STAGE in package repo; do
  "${REPO_DIR}/dist/cloudflared-builder" \
    -version "${CF_VERSION}" \
    -source-commit "${CF_SOURCE_COMMIT}" \
    -revision "${CF_REVISION}" \
    -repo-dir "${REPO_DIR}" \
    -work-dir "${WORK_DIR}" \
    -pkg-repo-dir "${PKG_REPO_DIR}" \
    "${STAGE}"
done
