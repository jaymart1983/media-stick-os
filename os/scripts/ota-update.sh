#!/usr/bin/env bash
set -euo pipefail

# Lightweight atomic OTA updater for cec-bridge ARM64 release binaries.
# Usage: ota-update.sh <release-tag> (e.g. v0.1.0)

REPO="${MEDIA_STICK_REPO:-jaymart1983/media-stick-os}"
TAG="${1:-latest}"
ARCH="arm64"
INSTALL_BIN="/usr/local/bin/cec-bridge"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

if [[ "${TAG}" == "latest" ]]; then
  BASE_URL="https://github.com/${REPO}/releases/latest/download"
else
  BASE_URL="https://github.com/${REPO}/releases/download/${TAG}"
fi

echo "[ota] Downloading cec-bridge-linux-${ARCH} from ${BASE_URL}..."
curl -fsSL "${BASE_URL}/cec-bridge-linux-${ARCH}" -o "${TMP_DIR}/cec-bridge"
curl -fsSL "${BASE_URL}/SHA256SUMS" -o "${TMP_DIR}/SHA256SUMS"

(
  cd "${TMP_DIR}"
  grep "cec-bridge-linux-${ARCH}" SHA256SUMS | awk '{print $1 "  cec-bridge"}' | sha256sum -c -
)

chmod 0755 "${TMP_DIR}/cec-bridge"
mv -f "${TMP_DIR}/cec-bridge" "${INSTALL_BIN}"
systemctl restart media-stick-cec-bridge.service || true
echo "[ota] Successfully updated ${INSTALL_BIN}."
