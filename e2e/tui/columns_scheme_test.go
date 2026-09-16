package tuie2e

import (
	"fmt"
	"sort"
	"testing"
)

// TestColumnsSchemeKeepsEqualWidthColumns drives the ultrawide workflow the
// columns scheme exists for through a real daemon-backed client: with
// startup.tiling_scheme = "columns", each n opens a new full-height column and
// every column is the same width, so three panes are thirds and a fourth makes
// quarters. A '-' (SplitFocusedHorizontal) then stacks a pane inside the
// focused column without changing any column width, and closing a pane hands
// its width back to the remaining columns equally.
//
// Geometry is read back from the daemon so the assertion is on placed panes,
// not on a rendered approximation. The daemon path matters on its own: a pane
// created there arrives through a state sync and is inserted by TileAllWindows
// rather than the local AddWindow path.
func TestColumnsSchemeKeepsEqualWidthColumns(t *testing.T) {
	base := t.TempDir()
	writeConfig(t, base, "[startup]\ntiled = true\ntiling_scheme = \"columns\"\n")

	term := startIn(t, base, startOpts{cols: 200, rows: 40, args: []string{"new", "cols"}})
	killDaemon(t, base)
	waitBoot(t, term)

	columns := func(what string, n int) []winRect {
		t.Helper()
		rects := waitForSettledGeometry(t, base, n)
		sort.Slice(rects, func(i, j int) bool { return rects[i].X < rects[j].X })
		y0, h0 := rects[0].Y, rects[0].Height
		total := 0
		for _, r := range rects {
			t.Logf("%s: window %s: (%d,%d) %dx%d", what, r.ID, r.X, r.Y, r.Width, r.Height)
			if r.Y != y0 || r.Height != h0 {
				t.Errorf("%s: window %s is not a full-height column like the first (%dx@Y=%d)", what, r.ID, h0, y0)
			}
			total += r.Width
		}
		want := total / n
		for _, r := range rects {
			if r.Width < want-1 || r.Width > want+1 {
				t.Errorf("%s: window %s is %d wide, want %d±1 (equal columns)", what, r.ID, r.Width, want)
			}
		}
		return rects
	}

	for i := 1; i <= 3; i++ {
		newWindow(t, term)
		waitWindowCount(t, term, i, fmt.Sprintf("after window #%d", i))
	}
	columns("three columns", 3)

	newWindow(t, term)
	waitWindowCount(t, term, 4, "after window #4")
	columns("four columns", 4)

	// Stack a pane under the focused column with the window-management '-'
	// binding (the same SplitFocusedHorizontal as ctrl+b -).
	if err := term.SendKeys("-"); err != nil {
		t.Fatalf("send '-': %v", err)
	}
	waitWindowCount(t, term, 5, "after forced horizontal split")
	rects := waitForSettledGeometry(t, base, 5)
	full := 0
	widths := map[int]int{}
	for _, r := range rects {
		t.Logf("after stack: window %s: (%d,%d) %dx%d", r.ID, r.X, r.Y, r.Width, r.Height)
		widths[r.Width]++
	}
	h0 := rects[0].Height
	for _, r := range rects {
		if r.Height > h0 {
			h0 = r.Height
		}
	}
	for _, r := range rects {
		if r.Height == h0 {
			full++
		}
	}
	if full != 3 {
		t.Errorf("after '-': expected 3 full-height columns beside the stacked pair, got %d", full)
	}
	lo, hi := 1<<30, 0
	for w := range widths {
		lo, hi = min(lo, w), max(hi, w)
	}
	if hi-lo > 1 {
		t.Errorf("after '-': a stacked pane changed a column width: widths %v", widths)
	}

	// Close the stacked pane and then one column: back to three equal columns.
	for i := 4; i >= 3; i-- {
		out, err := tuiosCLI(t, base, "run-command", "CloseWindow")
		if err != nil {
			t.Fatalf("run-command CloseWindow: %v\n%s", err, out)
		}
		waitWindowCount(t, term, i, fmt.Sprintf("after closing down to %d", i))
	}
	columns("after closing two", 3)
	t.Logf("rendered layout:\n%s", term.Snapshot())
	alive(t, term, "after verifying column widths")
}
