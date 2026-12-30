package cec

import (
	"fmt"
	"strconv"
	"strings"
)

// Key represents a normalized remote control key from HDMI-CEC (Samsung Anynet+).
type Key string

const (
	KeyUp          Key = "Up"
	KeyDown        Key = "Down"
	KeyLeft        Key = "Left"
	KeyRight       Key = "Right"
	KeySelect      Key = "Select"
	KeyBack        Key = "Back"
	KeyPlay        Key = "Play"
	KeyPause       Key = "Pause"
	KeyPlayPause   Key = "PlayPause"
	KeyStop        Key = "Stop"
	KeyRewind      Key = "Rewind"
	KeyFastForward Key = "FastForward"
	KeySubtitles   Key = "Subtitles"
	KeyInfo        Key = "Info"
)

// Action describes how a CEC key maps to both the /tv UI (uinput) and mpv playback.
type Action struct {
	Key        Key
	LinuxKey   uint16 // Linux input-event-codes.h keycode for uinput
	UIKeyName  string // Browser KeyboardEvent.key equivalent
	MPVCommand []any  // Optional mpv JSON IPC command when playback is active
}

// Standard Linux input-event-codes.h constants.
const (
	LinuxKeyEsc         uint16 = 1
	LinuxKeyBackSpace   uint16 = 14
	LinuxKeyEnter       uint16 = 28
	LinuxKeyUp          uint16 = 103
	LinuxKeyLeft        uint16 = 105
	LinuxKeyRight       uint16 = 106
	LinuxKeyDown        uint16 = 108
	LinuxKeyPause       uint16 = 119
	LinuxKeyStop        uint16 = 128
	LinuxKeyPlayPause   uint16 = 164
	LinuxKeyRewind      uint16 = 168
	LinuxKeyPlay        uint16 = 207
	LinuxKeyFastForward uint16 = 208
	LinuxKeySubtitle    uint16 = 370
	LinuxKeyInfo        uint16 = 358
)

// cecCodeMap maps HDMI-CEC 1.4/2.0 User Control Pressed (0x44) opcodes
// (including Samsung Anynet+ remote mappings) to normalized Actions.
var cecCodeMap = map[uint8]Action{
	0x00: {Key: KeySelect, LinuxKey: LinuxKeyEnter, UIKeyName: "Enter", MPVCommand: []any{"cycle", "pause"}},
	0x01: {Key: KeyUp, LinuxKey: LinuxKeyUp, UIKeyName: "ArrowUp", MPVCommand: []any{"seek", 30, "relative"}},
	0x02: {Key: KeyDown, LinuxKey: LinuxKeyDown, UIKeyName: "ArrowDown", MPVCommand: []any{"seek", -30, "relative"}},
	0x03: {Key: KeyLeft, LinuxKey: LinuxKeyLeft, UIKeyName: "ArrowLeft", MPVCommand: []any{"seek", -10, "relative"}},
	0x04: {Key: KeyRight, LinuxKey: LinuxKeyRight, UIKeyName: "ArrowRight", MPVCommand: []any{"seek", 10, "relative"}},
	0x0D: {Key: KeyBack, LinuxKey: LinuxKeyBackSpace, UIKeyName: "Escape", MPVCommand: []any{"quit"}},
	0x35: {Key: KeyInfo, LinuxKey: LinuxKeyInfo, UIKeyName: "i", MPVCommand: []any{"show-progress"}},
	0x44: {Key: KeyPlay, LinuxKey: LinuxKeyPlayPause, UIKeyName: "MediaPlayPause", MPVCommand: []any{"set_property", "pause", false}},
	0x45: {Key: KeyStop, LinuxKey: LinuxKeyStop, UIKeyName: "Escape", MPVCommand: []any{"quit"}},
	0x46: {Key: KeyPause, LinuxKey: LinuxKeyPause, UIKeyName: "MediaPlayPause", MPVCommand: []any{"set_property", "pause", true}},
	0x48: {Key: KeyRewind, LinuxKey: LinuxKeyRewind, UIKeyName: "MediaRewind", MPVCommand: []any{"seek", -15, "relative"}},
	0x49: {Key: KeyFastForward, LinuxKey: LinuxKeyFastForward, UIKeyName: "MediaFastForward", MPVCommand: []any{"seek", 15, "relative"}},
	0x51: {Key: KeySubtitles, LinuxKey: LinuxKeySubtitle, UIKeyName: "c", MPVCommand: []any{"cycle", "sub"}},
	0x60: {Key: KeyPlayPause, LinuxKey: LinuxKeyPlayPause, UIKeyName: "MediaPlayPause", MPVCommand: []any{"cycle", "pause"}},
	// Samsung Anynet+ sometimes sends Play/Pause via 0x61 (Pause Function) or 0x71 (Blue) for subtitles.
	0x61: {Key: KeyPause, LinuxKey: LinuxKeyPause, UIKeyName: "MediaPlayPause", MPVCommand: []any{"set_property", "pause", true}},
	0x71: {Key: KeySubtitles, LinuxKey: LinuxKeySubtitle, UIKeyName: "c", MPVCommand: []any{"cycle", "sub"}},
}

// LookupCode resolves a raw HDMI-CEC User Control Pressed byte to an Action.
func LookupCode(code uint8) (Action, bool) {
	act, ok := cecCodeMap[code]
	return act, ok
}

// ParseMonitorLine parses a single line from `cec-ctl --monitor` output and
// returns the corresponding Action if it represents a User Control Pressed key.
//
// Example cec-ctl --monitor lines:
//
//	Received from TV to Playback Device 1 (0 to 4): USER_CONTROL_PRESSED (0x44): ui-cmd=up (0x01)
//	Received from TV to Playback Device 1 (0 to 4): USER_CONTROL_PRESSED (0x44): ui-cmd=select (0x00)
func ParseMonitorLine(line string) (Action, bool, error) {
	if !strings.Contains(line, "USER_CONTROL_PRESSED") {
		return Action{}, false, nil
	}
	idx := strings.Index(line, "ui-cmd=")
	if idx == -1 {
		return Action{}, false, fmt.Errorf("missing ui-cmd in line: %q", line)
	}
	rest := line[idx:]
	open := strings.Index(rest, "(0x")
	closeIdx := strings.Index(rest, ")")
	if open == -1 || closeIdx == -1 || closeIdx <= open+3 {
		return Action{}, false, fmt.Errorf("malformed ui-cmd hex code in line: %q", line)
	}
	hexStr := rest[open+3 : closeIdx]
	val, err := strconv.ParseUint(hexStr, 16, 8)
	if err != nil {
		return Action{}, false, fmt.Errorf("invalid ui-cmd hex %q: %w", hexStr, err)
	}
	act, ok := LookupCode(uint8(val))
	return act, ok, nil
}
