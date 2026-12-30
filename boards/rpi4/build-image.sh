#!/usr/bin/env bash
set -euo pipefail

# Reproducible Raspberry Pi 4 (ARM64) Media Stick OS overlay & image builder.
# Usage:
#   ./boards/rpi4/build-image.sh [--base-img /path/to/raspios-lite-arm64.img] [--out out/media-stick-rpi4.img]
#
# Without --base-img, builds the ARM64 cec-bridge binary and stages the complete
# rootfs + boot overlay in out/rpi4-overlay/ ready to copy onto any Pi OS Lite SD card.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck source=/dev/null
source "${ROOT_DIR}/boards/rpi4/board.conf"

BASE_IMG=""
OUT_IMG="${ROOT_DIR}/out/media-stick-rpi4.img"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --base-img) BASE_IMG="$2"; shift 2 ;;
    --out) OUT_IMG="$2"; shift 2 ;;
    *) echo "Unknown argument: $1" >&2; exit 1 ;;
  esac
done

OVERLAY_DIR="${ROOT_DIR}/out/rpi4-overlay"
rm -rf "${OVERLAY_DIR}"
mkdir -p \
  "${OVERLAY_DIR}/boot" \
  "${OVERLAY_DIR}/rootfs/usr/local/bin" \
  "${OVERLAY_DIR}/rootfs/usr/local/lib/media-stick" \
  "${OVERLAY_DIR}/rootfs/etc/systemd/system" \
  "${OVERLAY_DIR}/rootfs/etc/media-stick"

echo "[rpi4] Cross-compiling cec-bridge for linux/${ARCH}..."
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
cp "${ROOT_DIR}/os/boot/media-stick.conf.example" "${OVERLAY_DIR}/boot/media-stick.conf.example"

cat > "${OVERLAY_DIR}/boot/config-media-stick.txt" <<EOF
# Append to /boot/firmware/config.txt for 4K60 HEVC + HDMI-CEC on Raspberry Pi 4
${BOOT_CONFIG_EXTRA}
EOF

echo "[rpi4] Staged overlay at ${OVERLAY_DIR}"

if [[ -z "${BASE_IMG}" ]]; then
  echo "[rpi4] No --base-img provided; overlay build complete."
  echo "[rpi4] Required apt packages on target: ${PACKAGES}"
  exit 0
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "[rpi4] Root privileges required to loop-mount ${BASE_IMG} (re-run with sudo)." >&2
  exit 1
fi

mkdir -p "$(dirname "${OUT_IMG}")"
cp "${BASE_IMG}" "${OUT_IMG}"

LOOP_DEV="$(losetup --find --show --partscan "${OUT_IMG}")"
MNT_DIR="$(mktemp -d)"
cleanup() {
  umount "${MNT_DIR}/boot/firmware" 2>/dev/null || true
  umount "${MNT_DIR}" 2>/dev/null || true
  losetup -d "${LOOP_DEV}" 2>/dev/null || true
  rm -rf "${MNT_DIR}"
}
trap cleanup EXIT

mount "${LOOP_DEV}p2" "${MNT_DIR}"
mkdir -p "${MNT_DIR}/boot/firmware"
mount "${LOOP_DEV}p1" "${MNT_DIR}/boot/firmware"

cp -a "${OVERLAY_DIR}/rootfs/." "${MNT_DIR}/"
cp "${OVERLAY_DIR}/boot/media-stick.conf.example" "${MNT_DIR}/boot/firmware/"
if ! grep -q "hdmi_enable_4kp60=1" "${MNT_DIR}/boot/firmware/config.txt" 2>/dev/null; then
  printf '\n%s\n' "${BOOT_CONFIG_EXTRA}" >> "${MNT_DIR}/boot/firmware/config.txt"
fi

echo "[rpi4] Wrote customized image to ${OUT_IMG}"
