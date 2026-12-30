package mpv

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"sync"
	"time"
)

// BoardProfile controls hardware-accelerated decode and video output flags for mpv.
type BoardProfile struct {
	Name             string
	HWDec            string
	VO               string
	AudioPassthrough bool
}

// ProfileForBoard returns the tuned mpv hardware profile for a supported board.
func ProfileForBoard(board string, audioPassthrough bool) BoardProfile {
	switch board {
	case "radxa-zero-3w":
		return BoardProfile{
			Name:             "radxa-zero-3w",
			HWDec:            "rkmpp",
			VO:               "gpu",
			AudioPassthrough: audioPassthrough,
		}
	default:
		return BoardProfile{
			Name:             "rpi4",
			HWDec:            "drm-copy",
			VO:               "gpu",
			AudioPassthrough: audioPassthrough,
		}
	}
}

// PlayRequest describes a media item to launch in fullscreen mpv.
type PlayRequest struct {
	URL          string  `json:"url"`
	Title        string  `json:"title,omitempty"`
	StartSeconds float64 `json:"start_seconds,omitempty"`
	SubtitleURL  string  `json:"subtitle_url,omitempty"`
	SubtitleID   string  `json:"subtitle_id,omitempty"`
}

// Status reports current mpv playback state for /tv resume-position callbacks.
type Status struct {
	Playing     bool    `json:"playing"`
	Paused      bool    `json:"paused"`
	URL         string  `json:"url,omitempty"`
	Title       string  `json:"title,omitempty"`
	PositionSec float64 `json:"position_sec"`
	DurationSec float64 `json:"duration_sec"`
}

// Controller manages an mpv process and communicates with it over its JSON IPC Unix socket.
type Controller struct {
	mu         sync.Mutex
	socketPath string
	mpvBin     string
	profile    BoardProfile
	cmd        *exec.Cmd
	activeURL  string
	activeTit  string
	dialer     func(ctx context.Context, socketPath string) (net.Conn, error)
}

// NewController creates a new mpv IPC controller.
func NewController(socketPath string, profile BoardProfile) *Controller {
	return &Controller{
		socketPath: socketPath,
		mpvBin:     "mpv",
		profile:    profile,
		dialer: func(ctx context.Context, path string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", path)
		},
	}
}

// BuildArgs constructs the mpv CLI arguments for a given PlayRequest.
func (c *Controller) BuildArgs(req PlayRequest) []string {
	args := []string{
		"--fs",
		"--no-terminal",
		"--force-window=yes",
		"--keep-open=no",
		fmt.Sprintf("--input-ipc-server=%s", c.socketPath),
		fmt.Sprintf("--hwdec=%s", c.profile.HWDec),
		fmt.Sprintf("--vo=%s", c.profile.VO),
		"--gpu-context=wayland",
	}
	if c.profile.AudioPassthrough {
		args = append(args, "--audio-spdif=ac3,eac3,dts")
	}
	if req.StartSeconds > 0 {
		args = append(args, fmt.Sprintf("--start=%.2f", req.StartSeconds))
	}
	if req.SubtitleURL != "" {
		args = append(args, fmt.Sprintf("--sub-file=%s", req.SubtitleURL))
	}
	if req.SubtitleID != "" {
		args = append(args, fmt.Sprintf("--sid=%s", req.SubtitleID))
	}
	if req.Title != "" {
		args = append(args, fmt.Sprintf("--force-media-title=%s", req.Title))
	}
	args = append(args, req.URL)
	return args
}

// Play stops any active mpv instance and launches a new fullscreen playback session.
func (c *Controller) Play(ctx context.Context, req PlayRequest) error {
	if req.URL == "" {
		return errors.New("url is required")
	}
	_ = c.Stop(ctx)

	c.mu.Lock()
	defer c.mu.Unlock()

	_ = os.Remove(c.socketPath)
	args := c.BuildArgs(req)
	cmd := exec.Command(c.mpvBin, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start mpv: %w", err)
	}
	c.cmd = cmd
	c.activeURL = req.URL
	c.activeTit = req.Title

	go func(proc *exec.Cmd) {
		_ = proc.Wait()
		c.mu.Lock()
		if c.cmd == proc {
			c.cmd = nil
			c.activeURL = ""
			c.activeTit = ""
		}
		c.mu.Unlock()
	}(cmd)

	return nil
}

// IsPlaying reports whether an mpv process is currently managed or the IPC socket is reachable.
func (c *Controller) IsPlaying() bool {
	c.mu.Lock()
	if c.cmd != nil {
		c.mu.Unlock()
		return true
	}
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	conn, err := c.dialer(ctx, c.socketPath)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// SendCommand sends a raw mpv JSON IPC command and returns the parsed response data.
func (c *Controller) SendCommand(ctx context.Context, command ...any) (any, error) {
	conn, err := c.dialer(ctx, c.socketPath)
	if err != nil {
		return nil, fmt.Errorf("connect mpv ipc: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	}

	payload, err := json.Marshal(map[string]any{"command": command})
	if err != nil {
		return nil, err
	}
	payload = append(payload, '\n')
	if _, err := conn.Write(payload); err != nil {
		return nil, fmt.Errorf("write mpv ipc: %w", err)
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("read mpv ipc: %w", err)
		}
		return nil, errors.New("empty response from mpv ipc")
	}

	var resp struct {
		Data  any    `json:"data"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("decode mpv ipc response: %w", err)
	}
	if resp.Error != "" && resp.Error != "success" {
		return nil, fmt.Errorf("mpv error: %s", resp.Error)
	}
	return resp.Data, nil
}

// Stop gracefully exits mpv via IPC and terminates the process if still running.
func (c *Controller) Stop(ctx context.Context) error {
	_, _ = c.SendCommand(ctx, "quit")
	c.mu.Lock()
	proc := c.cmd
	c.cmd = nil
	c.activeURL = ""
	c.activeTit = ""
	c.mu.Unlock()

	if proc != nil && proc.Process != nil {
		_ = proc.Process.Kill()
	}
	return nil
}

// Status queries live playback position, duration, and pause state from mpv.
func (c *Controller) Status(ctx context.Context) Status {
	c.mu.Lock()
	st := Status{
		URL:   c.activeURL,
		Title: c.activeTit,
	}
	c.mu.Unlock()

	pausedVal, err := c.SendCommand(ctx, "get_property", "pause")
	if err != nil {
		return st
	}
	st.Playing = true
	if b, ok := pausedVal.(bool); ok {
		st.Paused = b
	}
	if posVal, err := c.SendCommand(ctx, "get_property", "time-pos"); err == nil {
		if f, ok := posVal.(float64); ok {
			st.PositionSec = f
		}
	}
	if durVal, err := c.SendCommand(ctx, "get_property", "duration"); err == nil {
		if f, ok := durVal.(float64); ok {
			st.DurationSec = f
		}
	}
	return st
}
