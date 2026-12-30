package main

import (
	"bufio"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jaymart1983/media-stick-os/internal/bridge"
	"github.com/jaymart1983/media-stick-os/internal/cec"
	"github.com/jaymart1983/media-stick-os/internal/mpv"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	board := envOr("MEDIA_STICK_BOARD", "rpi4")
	cecDevice := envOr("CEC_DEVICE", "/dev/cec0")
	listenAddr := envOr("BRIDGE_ADDR", "127.0.0.1:18442")
	mpvSocket := envOr("MPV_SOCKET", "/run/media-stick/mpv.sock")
	audioPassthrough := envOr("AUDIO_PASSTHROUGH", "true") == "true"

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	profile := mpv.ProfileForBoard(board, audioPassthrough)
	player := mpv.NewController(mpvSocket, profile)

	httpSrv := &http.Server{
		Addr:              listenAddr,
		Handler:           bridge.NewServer(player, board),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("cec-bridge listening on http://%s (board=%s hwdec=%s cec=%s)", listenAddr, board, profile.HWDec, cecDevice)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	go runCECMonitor(ctx, cecDevice, player)

	<-ctx.Done()
	log.Println("shutting down cec-bridge...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = player.Stop(shutdownCtx)
	_ = httpSrv.Shutdown(shutdownCtx)
}

// runCECMonitor configures the HDMI-CEC playback device (Samsung Anynet+ compatible)
// and dispatches remote key presses to mpv when playing or to ydotool/uinput for /tv UI.
func runCECMonitor(ctx context.Context, cecDevice string, player *mpv.Controller) {
	if _, err := os.Stat(cecDevice); err != nil {
		log.Printf("CEC device %s not present (%v); HTTP bridge running without CEC input", cecDevice, err)
		return
	}

	// Register as Playback Device with OSD name "MediaStick" for Samsung Anynet+.
	_ = exec.CommandContext(ctx, "cec-ctl", "-d", cecDevice, "--playback", "--osd-name", "MediaStick").Run()

	for {
		if ctx.Err() != nil {
			return
		}
		cmd := exec.CommandContext(ctx, "cec-ctl", "-d", cecDevice, "--monitor")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			log.Printf("cec-ctl pipe error: %v", err)
			time.Sleep(2 * time.Second)
			continue
		}
		if err := cmd.Start(); err != nil {
			log.Printf("cec-ctl start error: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}

		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			act, ok, err := cec.ParseMonitorLine(scanner.Text())
			if err != nil {
				log.Printf("cec parse warning: %v", err)
				continue
			}
			if !ok {
				continue
			}
			dispatchAction(ctx, act, player)
		}
		_ = cmd.Wait()
		time.Sleep(1 * time.Second)
	}
}

func dispatchAction(ctx context.Context, act cec.Action, player *mpv.Controller) {
	if player.IsPlaying() && len(act.MPVCommand) > 0 {
		cmdCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()
		if _, err := player.SendCommand(cmdCtx, act.MPVCommand...); err != nil {
			log.Printf("mpv IPC error for key %s: %v", act.Key, err)
		}
		return
	}

	// When browsing the /tv kiosk UI, emit a Linux uinput key event via ydotool.
	if err := emitUInputKey(ctx, act.LinuxKey); err != nil {
		log.Printf("uinput key %s (%d) failed: %v", act.Key, act.LinuxKey, err)
	}
}

func emitUInputKey(ctx context.Context, linuxKey uint16) error {
	keyArg := strconv.Itoa(int(linuxKey))
	// ydotool key <keycode>:1 <keycode>:0 (press & release)
	return exec.CommandContext(ctx, "ydotool", "key", keyArg+":1", keyArg+":0").Run()
}
