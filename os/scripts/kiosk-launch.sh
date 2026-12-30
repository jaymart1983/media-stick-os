#!/usr/bin/env bash
set -euo pipefail

# Launches fullscreen Wayland kiosk (cage + Chromium) pointed at ${MEDIA_SERVER_URL}/tv.

if [[ -f /etc/media-stick/env ]]; then
  # shellcheck source=/dev/null
  source /etc/media-stick/env
fi

MEDIA_SERVER_URL="${MEDIA_SERVER_URL:-https://media.example.com}"
TARGET_URL="${MEDIA_SERVER_URL%/}/tv?bridge=http://127.0.0.1:18442"

BROWSER_BIN="chromium"
if ! command -v "${BROWSER_BIN}" >/dev/null 2>&1; then
  BROWSER_BIN="chromium-browser"
fi

exec cage -s -- "${BROWSER_BIN}" \
  --kiosk \
  --ozone-platform=wayland \
  --enable-features=UseOzonePlatform \
  --no-first-run \
  --disable-infobars \
  --disable-session-crashed-bubble \
  --disable-translate \
  --autoplay-policy=no-user-gesture-required \
  --check-for-update-interval=31536000 \
  "${TARGET_URL}"
