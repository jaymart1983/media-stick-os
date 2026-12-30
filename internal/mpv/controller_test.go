package mpv

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestProfileForBoard(t *testing.T) {
	rpi := ProfileForBoard("rpi4", true)
	if rpi.HWDec != "drm-copy" || !rpi.AudioPassthrough {
		t.Fatalf("unexpected rpi4 profile: %+v", rpi)
	}

	radxa := ProfileForBoard("radxa-zero-3w", false)
	if radxa.HWDec != "rkmpp" || radxa.AudioPassthrough {
		t.Fatalf("unexpected radxa-zero-3w profile: %+v", radxa)
	}
}

func TestBuildArgs(t *testing.T) {
	ctrl := NewController("/tmp/test-mpv.sock", ProfileForBoard("rpi4", true))
	args := ctrl.BuildArgs(PlayRequest{
		URL:          "https://media.example.com/stream/123.mkv",
		Title:        "Sample Movie",
		StartSeconds: 42.5,
		SubtitleURL:  "https://media.example.com/subs/123.vtt",
		SubtitleID:   "1",
	})

	for _, want := range []string{
		"--fs",
		"--input-ipc-server=/tmp/test-mpv.sock",
		"--hwdec=drm-copy",
		"--audio-spdif=ac3,eac3,dts",
		"--start=42.50",
		"--sub-file=https://media.example.com/subs/123.vtt",
		"--sid=1",
		"--force-media-title=Sample Movie",
		"https://media.example.com/stream/123.mkv",
	} {
		if !slices.Contains(args, want) {
			t.Errorf("expected arg %q in %v", want, args)
		}
	}
}

func TestIPCCommandsAndStatus(t *testing.T) {
	sockPath := filepath.Join(t.TempDir(), "mpv.sock")
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer ln.Close()

	// Mock mpv JSON IPC server
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				sc := bufio.NewScanner(c)
				if !sc.Scan() {
					return
				}
				var req struct {
					Command []any `json:"command"`
				}
				_ = json.Unmarshal(sc.Bytes(), &req)

				resp := map[string]any{"error": "success"}
				if len(req.Command) == 2 && req.Command[0] == "get_property" {
					switch req.Command[1] {
					case "pause":
						resp["data"] = false
					case "time-pos":
						resp["data"] = 123.4
					case "duration":
						resp["data"] = 3600.0
					}
				}
				b, _ := json.Marshal(resp)
				_, _ = c.Write(append(b, '\n'))
			}(conn)
		}
	}()

	ctrl := NewController(sockPath, ProfileForBoard("rpi4", true))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if !ctrl.IsPlaying() {
		t.Fatal("expected IsPlaying() true when mock socket is listening")
	}

	if _, err := ctrl.SendCommand(ctx, "seek", 10, "relative"); err != nil {
		t.Fatalf("SendCommand seek failed: %v", err)
	}

	st := ctrl.Status(ctx)
	if !st.Playing || st.Paused || st.PositionSec != 123.4 || st.DurationSec != 3600.0 {
		t.Fatalf("unexpected status: %+v", st)
	}
}
