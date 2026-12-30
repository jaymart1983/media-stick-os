#!/usr/bin/env bash
set -euo pipefail

# Reads /boot/firmware/media-stick.conf (or /boot/media-stick.conf) on boot,
# configures Wi-Fi and writes /etc/media-stick/env for cec-bridge and kiosk services.

CONF_FILE=""
for candidate in /boot/firmware/media-stick.conf /boot/media-stick.conf; do
  if [[ -f "${candidate}" ]]; then
    CONF_FILE="${candidate}"
    break
  fi
done

mkdir -p /etc/media-stick /run/media-stick

if [[ -z "${CONF_FILE}" ]]; then
  echo "[first-boot] No media-stick.conf found on /boot; keeping existing config."
  exit 0
fi

# shellcheck source=/dev/null
source "${CONF_FILE}"

BOARD_PROFILE="${BOARD_PROFILE:-rpi4}"
AUDIO_PASSTHROUGH="${AUDIO_PASSTHROUGH:-true}"
MEDIA_SERVER_URL="${MEDIA_SERVER_URL:-https://media.example.com}"
WIFI_COUNTRY="${WIFI_COUNTRY:-US}"

cat > /etc/media-stick/env <<EOF
MEDIA_STICK_BOARD=${BOARD_PROFILE}
MEDIA_SERVER_URL=${MEDIA_SERVER_URL}
AUDIO_PASSTHROUGH=${AUDIO_PASSTHROUGH}
CEC_DEVICE=/dev/cec0
BRIDGE_ADDR=127.0.0.1:18442
MPV_SOCKET=/run/media-stick/mpv.sock
EOF
chmod 0644 /etc/media-stick/env

if [[ -n "${WIFI_SSID:-}" && -n "${WIFI_PSK:-}" ]]; then
  if command -v nmcli >/dev/null 2>&1; then
    nmcli radio wifi on || true
    nmcli dev wifi connect "${WIFI_SSID}" password "${WIFI_PSK}" || true
  else
    cat > /etc/wpa_supplicant/wpa_supplicant.conf <<EOF
ctrl_interface=DIR=/var/run/wpa_supplicant GROUP=netdev
update_config=1
country=${WIFI_COUNTRY}

network={
    ssid="${WIFI_SSID}"
    psk="${WIFI_PSK}"
}
EOF
    chmod 0600 /etc/wpa_supplicant/wpa_supplicant.conf
    systemctl restart wpa_supplicant || true
  fi
fi

echo "[first-boot] Applied configuration from ${CONF_FILE} (board=${BOARD_PROFILE})."
