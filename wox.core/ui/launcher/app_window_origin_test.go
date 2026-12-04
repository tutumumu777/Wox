package launcher

import (
	"testing"

	woxui "wox/ui/runtime"
)

// TestLauncherWindowOriginKeepsShowPositionOnStaleBounds guards the launcher
// against jumping to the top-left corner after results load.
//
// Pressing the hotkey centers the launcher through the show position, then the
// arriving results trigger a resize that deliberately inherits the live origin
// instead of re-centering. On Linux the first Bounds() read after mapping can
// still report 0,0, and inheriting that value dragged a centered window back to
// the corner, which looked like the launcher was stuck in the top-left.
func TestLauncherWindowOriginKeepsShowPositionOnStaleBounds(t *testing.T) {
	params := showAppParams{
		Position: position{Type: "mouse_screen", X: 1495, Y: 798},
	}
	// A result-driven resize (useShowPosition=false) with a not-yet-synced origin.
	x, y, _ := launcherWindowOrigin(params, woxui.Rect{X: 0, Y: 0, Width: 850, Height: 75}, 229, false, 0)
	if x != 1495 || y != 798 {
		t.Fatalf("stale origin moved the launcher to (%v,%v), want the show position (1495,798)", x, y)
	}
}

// TestLauncherWindowOriginHonorsLiveOrigin makes sure the fallback above only
// fires for the invalid origin and never overrides a real window position,
// which is what a user drag or a prior resize relies on.
func TestLauncherWindowOriginHonorsLiveOrigin(t *testing.T) {
	params := showAppParams{
		Position: position{Type: "mouse_screen", X: 1495, Y: 798},
	}
	x, _, _ := launcherWindowOrigin(params, woxui.Rect{X: 200, Y: 100, Width: 850, Height: 75}, 229, false, 0)
	if x != 200 {
		t.Fatalf("live origin x = %v, want 200", x)
	}
}

// TestLauncherWindowOriginUsesShowPositionOnFirstShow covers the unhidden path
// so a centered first show still lands on the computed target.
func TestLauncherWindowOriginUsesShowPositionOnFirstShow(t *testing.T) {
	params := showAppParams{
		Position: position{Type: "mouse_screen", X: 1495, Y: 798},
	}
	x, y, _ := launcherWindowOrigin(params, woxui.Rect{}, 75, true, 0)
	if x != 1495 || y != 798 {
		t.Fatalf("first show origin = (%v,%v), want (1495,798)", x, y)
	}
}
