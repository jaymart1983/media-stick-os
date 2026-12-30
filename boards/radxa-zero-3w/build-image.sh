#!/usr/bin/env bash
set -euo pipefail

# Reproducible Radxa Zero 3W (RK3566 ARM64) Media Stick OS overlay builder.
# Usage: ./boards/radxa-zero-3w/build-image.sh

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck source=/dev/null
source "${ROOT_DIR}/boards/radxa-zero-3w/board.conf"

OVERLAY_DIR="${ROOT_DIR}/out/radxa-zero-3w-overlay"
rm -rf "${OVERLAY_DIR}"
mkdir -p \
  "${OVERLAY_DIR}/boot" \
  "${OVERLAY_DIR}/rootfs/usr/local/bin" \
  "${OVERLAY_DIR}/rootfs/usr/local/lib/media-stick" \
  "${OVERLAY_DIR}/rootfs/etc/systemd/system"

echo "[radxa-zero-3w] Cross-compiling cec-bridge for linux/${ARCH}..."
(
  cd "${ROOT_DIR}"
  CGO_ENABLED=0 GOOS=linux GOARCH="${ARCH}" \
    go build -trimpath -ldflags="-s -w" \
    -o "${OVERLAY_DIR}/rootfs/usr/local/bin/cec-bridge" \
    ./cmd/cec-bridge
)

cp "${ROOT_DIR}/os/scripts/"*.sh "${OVERLAY_DIR}/rootfs/usr/local/lib/media-stick/"
chmod 0755 "${OVERLAY_DIR}/rootfs/usr/local/lib/media-stick/"*.sh
cp "${ROOT_DIR}/os/systemd/"*.service "${OVERLAY_DIR}/rootfs/etc/systemd/system/"
sed 's/BOARD_PROFILE="rpi4"/BOARD_PROFILE="radxa-zero-3w"/' \
  "${ROOT_DIR}/os/boot/media-stick.conf.example" > "${OVERLAY_DIR}/boot/media-stick.conf.example"

echo "[radxa-zero-3w] Staged overlay at ${OVERLAY_DIR}"
echo "[radxa-zero-3w] Target HWDEC=${HWDEC}, Wi-Fi chipset=${WIFI_CHIPSET}, packages: ${PACKAGES}"
