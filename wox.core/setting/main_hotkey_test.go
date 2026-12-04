package setting

import (
	"testing"
)

// TestDefaultLinuxMainHotkeyUsesAltSpace pins the Linux launcher hotkey.
//
// Ctrl+Space used to be the non-Omarchy default, but it collides with the
// input-method switch that fcitx5 and similar IMEs bind by default, so the
// launcher and the IME competed for one chord. Alt+Space is free on stock
// GNOME and on Omarchy, which already preferred it, so every Linux desktop now
// shares one default.
func TestDefaultLinuxMainHotkeyUsesAltSpace(t *testing.T) {
	if got := defaultLinuxMainHotkey(); got != "alt+space" {
		t.Fatalf("Linux main hotkey = %q, want alt+space", got)
	}
}
