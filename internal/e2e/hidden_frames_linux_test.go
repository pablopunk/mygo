//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestHiddenWindowDrawsNoFrames hides a window whose content never stops
// moving, as a status panel with a spinner: GTK goes on ticking the frame
// clock of a window it unmapped, which drew every frame of it out of
// sight for as long as the app ran. Shown again, with the keyboard or
// without, it moves on.
func TestHiddenWindowDrawsNoFrames(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts mygo.WindowOptions
		show func(*mygo.Window)
	}{
		{"window", mygo.WindowOptions{}, (*mygo.Window).Show},
		{"panel", mygo.WindowOptions{Panel: true, Frameless: true, Transparent: true, AlwaysOnTop: true, Hidden: true}, (*mygo.Window).ShowInactive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var painted atomic.Int32
			tc.opts.Title, tc.opts.Width, tc.opts.Height = "Hidden, moving", 272, 44
			tc.opts.Content = ui.View(func() {
				phase := ui.Loop(time.Second, ui.Linear)
				box := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Draw(func(*ui.Painter, ui.Rect) { painted.Add(1) })
				ui.Effect(func() {
					phase.Get()
					box.Repaint()
				})
			})
			w := newWindow(t, tc.opts)
			moves := func(what string) {
				t.Helper()
				from := painted.Load()
				eventually(t, what, func() bool { return painted.Load() > from+5 })
			}
			still := func(what string) {
				t.Helper()
				mygo.RunOnMain(func() {})
				from := painted.Load()
				time.Sleep(500 * time.Millisecond)
				// One may have been on its way.
				if n := painted.Load() - from; n > 1 {
					t.Fatalf("%s, the window drew %d frames in half a second", what, n)
				}
			}
			if tc.opts.Hidden {
				eventually(t, "the first frame, drawn hidden", func() bool { return painted.Load() > 0 })
				still("never shown")
				tc.show(w)
			}
			moves("frames as the window shows")
			for range 2 {
				w.Hide()
				still("hidden")
				tc.show(w)
				moves("frames as the window shows again")
			}
		})
	}
}
