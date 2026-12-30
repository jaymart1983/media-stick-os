# media-stick-os

Minimal, zero-ad, instant-boot Linux HDMI-CEC Media Stick OS for **Raspberry Pi 4 (ARM64)** and **Radxa Zero 3W (RK3566 ARM64)**. Driven directly by a **Samsung TV remote (Anynet+ HDMI-CEC)** and paired with any self-hosted `/tv` media UI.

## Architecture

1. **Fullscreen Wayland Kiosk (`cage` + Chromium):**
   - Boots directly into `${MEDIA_SERVER_URL}/tv?bridge=http://127.0.0.1:18442` with zero desktop chrome or ads.
2. **Go HDMI-CEC & `mpv` Bridge (`cmd/cec-bridge`):**
   - Registers on `/dev/cec0` as Playback Device `"MediaStick"` (Samsung Anynet+ compatible).
   - Routes Samsung TV remote keys (`Up/Down/Left/Right`, `Select`, `Back/Exit`, `Play/Pause`, `Rewind/FF`, `Subtitles`) to `ydotool`/`uinput` when browsing `/tv`, and directly to `mpv` JSON IPC during playback.
   - Exposes a local HTTP bridge on `http://127.0.0.1:18442` (`window.MediaTVBridge`) with `/health`, `/api/play`, `/api/pause`, `/api/seek`, `/api/subtitle`, `/api/stop`, and `/api/status` (live resume-position callbacks).
   - Launches fullscreen `mpv` with board-tuned hardware decode (`drm-copy` on RPi 4, `rkmpp` on Radxa Zero 3W) and HDMI audio passthrough (`--audio-spdif=ac3,eac3,dts`).
3. **Zero-Touch First-Boot Config:**
   - Drop a simple `media-stick.conf` on the FAT32 `/boot` partition (`WIFI_SSID`, `WIFI_PSK`, `MEDIA_SERVER_URL`), plug into your TV's HDMI port, and boot.

## Supported Boards

| Board | Status | Hardware Decode | HDMI-CEC | Build Script |
| :--- | :--- | :--- | :--- | :--- |
| **Raspberry Pi 4 (64-bit ARM64)** | Primary (V1 Ready) | `drm-copy` (4K60 HEVC + HDR10) | `/dev/cec0` | `boards/rpi4/build-image.sh` |
| **Radxa Zero 3W (RK3566 ARM64)** | Secondary (Profile Ready) | `rkmpp` (4K60 HEVC + Wi-Fi 6) | `/dev/cec0` | `boards/radxa-zero-3w/build-image.sh` |

## Quick Start (Raspberry Pi 4)

1. **Build the RPi 4 overlay (or customize a Raspberry Pi OS Lite 64-bit `.img`):**
   ```bash
   # Stage overlay only
   ./boards/rpi4/build-image.sh

   # Or inject directly into a downloaded Raspberry Pi OS Lite (64-bit) image
   sudo ./boards/rpi4/build-image.sh --base-img /path/to/raspios-lite-arm64.img
   ```
2. **Flash the SD card** with Raspberry Pi Imager or `dd`.
3. **Configure Wi-Fi & Media Server URL:**
   Copy `os/boot/media-stick.conf.example` to `/boot/firmware/media-stick.conf` on the SD card and fill in:
   ```ini
   WIFI_SSID="MyHomeWiFi"
   WIFI_PSK="your-wifi-password"
   WIFI_COUNTRY="US"
   MEDIA_SERVER_URL="https://media.example.com"
   AUDIO_PASSTHROUGH="true"
   BOARD_PROFILE="rpi4"
   ```
4. **Enable Samsung Anynet+ (HDMI-CEC):**
   - On your Samsung TV: **Settings → General → External Device Manager → Anynet+ (HDMI-CEC) → On**.
   - Plug the Raspberry Pi 4 into HDMI 1 (micro-HDMI port `HDMI0`, closest to USB-C power) and power on.
   - Select **MediaStick** on the TV input menu and navigate immediately with your Samsung remote.

## Development & Testing

```bash
go vet ./...
go test -race -v ./...
shellcheck os/scripts/*.sh boards/*/*.sh
```
