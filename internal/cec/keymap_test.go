package cec

import "testing"

func TestLookupCode(t *testing.T) {
	tests := []struct {
		code      uint8
		wantKey   Key
		wantLinux uint16
	}{
		{0x00, KeySelect, LinuxKeyEnter},
		{0x01, KeyUp, LinuxKeyUp},
		{0x02, KeyDown, LinuxKeyDown},
		{0x03, KeyLeft, LinuxKeyLeft},
		{0x04, KeyRight, LinuxKeyRight},
		{0x0D, KeyBack, LinuxKeyBackSpace},
		{0x44, KeyPlay, LinuxKeyPlayPause},
		{0x45, KeyStop, LinuxKeyStop},
		{0x46, KeyPause, LinuxKeyPause},
		{0x48, KeyRewind, LinuxKeyRewind},
		{0x49, KeyFastForward, LinuxKeyFastForward},
		{0x51, KeySubtitles, LinuxKeySubtitle},
		{0x71, KeySubtitles, LinuxKeySubtitle},
	}

	for _, tc := range tests {
		act, ok := LookupCode(tc.code)
		if !ok {
			t.Fatalf("LookupCode(0x%02x) returned !ok", tc.code)
		}
		if act.Key != tc.wantKey {
			t.Errorf("LookupCode(0x%02x).Key = %q, want %q", tc.code, act.Key, tc.wantKey)
		}
		if act.LinuxKey != tc.wantLinux {
			t.Errorf("LookupCode(0x%02x).LinuxKey = %d, want %d", tc.code, act.LinuxKey, tc.wantLinux)
		}
		if len(act.MPVCommand) == 0 {
			t.Errorf("LookupCode(0x%02x).MPVCommand is empty", tc.code)
		}
	}

	if _, ok := LookupCode(0xFE); ok {
		t.Fatal("expected unknown opcode 0xFE to return !ok")
	}
}

func TestParseMonitorLine(t *testing.T) {
	t.Run("valid Samsung Anynet+ Up press", func(t *testing.T) {
		line := "Received from TV to Playback Device 1 (0 to 4): USER_CONTROL_PRESSED (0x44): ui-cmd=up (0x01)"
		act, ok, err := ParseMonitorLine(line)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !ok || act.Key != KeyUp {
			t.Fatalf("got (%+v, %v), want KeyUp", act, ok)
		}
	})

	t.Run("valid Back/Exit press", func(t *testing.T) {
		line := "Received from TV to Playback Device 1 (0 to 4): USER_CONTROL_PRESSED (0x44): ui-cmd=exit (0x0d)"
		act, ok, err := ParseMonitorLine(line)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !ok || act.Key != KeyBack {
			t.Fatalf("got (%+v, %v), want KeyBack", act, ok)
		}
	})

	t.Run("non-key CEC line ignored", func(t *testing.T) {
		line := "Received from TV to Playback Device 1 (0 to 4): GIVE_OSD_NAME (0x46)"
		_, ok, err := ParseMonitorLine(line)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if ok {
			t.Fatal("expected non-key line to be ignored")
		}
	})

	t.Run("malformed line returns error", func(t *testing.T) {
		line := "Received from TV: USER_CONTROL_PRESSED (0x44): ui-cmd=broken"
		_, _, err := ParseMonitorLine(line)
		if err == nil {
			t.Fatal("expected error for malformed ui-cmd")
		}
	})
}
