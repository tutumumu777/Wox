package launcher

import "testing"

// TestResolveToggleVisibilityKeepsCachedStateWithoutNativeQuery pins the fallback
// that Windows and macOS rely on. Their native layers report no mapped state, so a
// cached "hidden" must keep selecting show. Reporting the window as visible there
// would leave the launcher stuck hidden, because hideWindow returns early when the
// cached flag already says hidden.
func TestResolveToggleVisibilityKeepsCachedStateWithoutNativeQuery(t *testing.T) {
	cases := []struct {
		name             string
		cached           bool
		native           bool
		nativeSupported  bool
		wantVisibleState bool
	}{
		{name: "unsupported hidden window shows", cached: false, native: true, nativeSupported: false, wantVisibleState: false},
		{name: "unsupported visible window hides", cached: true, native: false, nativeSupported: false, wantVisibleState: true},
		{name: "supported uses native mapped state", cached: true, native: false, nativeSupported: true, wantVisibleState: false},
		{name: "supported ignores stale cached hidden", cached: false, native: true, nativeSupported: true, wantVisibleState: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := resolveToggleVisibility(testCase.cached, testCase.native, testCase.nativeSupported)
			if got != testCase.wantVisibleState {
				t.Fatalf("resolveToggleVisibility(%t, %t, %t) = %t, want %t",
					testCase.cached, testCase.native, testCase.nativeSupported, got, testCase.wantVisibleState)
			}
		})
	}
}
