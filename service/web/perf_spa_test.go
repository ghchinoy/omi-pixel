package web

import (
	"os"
	"strings"
	"testing"
)

func TestAppJS_PerformanceQuickWins(t *testing.T) {
	data, err := os.ReadFile("assets/app.js")
	if err != nil {
		t.Fatalf("os.ReadFile(assets/app.js): %v", err)
	}
	src := string(data)

	// 8493d9a1: Hidden tabs pause processing polls and pagehide clears active timers.
	for _, needle := range []string{
		`function schedulePoll(`,
		`document.addEventListener("visibilitychange"`,
		`window.addEventListener("pagehide"`,
		`isDocumentHidden()`,
	} {
		if !strings.Contains(src, needle) {
			t.Errorf("assets/app.js missing hidden-tab polling guard %q", needle)
		}
	}

	// 30dcd4e5: Boot fetches /api/me concurrently with routeView() instead of blocking serially.
	if strings.Contains(src, "await fetchCurrentCaller();") {
		t.Errorf("assets/app.js still serially awaits fetchCurrentCaller() during boot")
	}
	if !strings.Contains(src, "waitForPendingCaller()") {
		t.Errorf("assets/app.js missing waitForPendingCaller() synchronization in views")
	}

	// a3b7ba0c: Speaker label edits opt out of refetching all Firestore transcript segments.
	if !strings.Contains(src, "/speakers?include_segments=false") {
		t.Errorf("assets/app.js speaker PATCH calls should pass ?include_segments=false")
	}
	if !strings.Contains(src, "function applySpeakerLabelsLocally(") {
		t.Errorf("assets/app.js missing local speaker label application helper")
	}
}
