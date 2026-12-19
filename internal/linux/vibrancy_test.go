//go:build linux && !android && (amd64 || arm64)

package linux

import "testing"

func TestBackdropBlurAppliesOnlyWhereTheCompositorSeesIt(t *testing.T) {
	for _, c := range []struct {
		name        string
		material    string
		transparent bool
		popover     bool
		minor       uint32
		want        bool
	}{
		{"glass window", "glass", true, false, 24, true},
		{"first GTK that reports it", "hud", true, false, 22, true},
		{"no material", "", true, false, 24, false},
		{"opaque window", "glass", false, false, 24, false},
		{"flyout popover", "glass", true, true, 24, false},
		{"GTK without the protocol", "glass", true, false, 20, false},
	} {
		if got := backdropBlurApplies(c.material, c.transparent, c.popover, c.minor); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBackdropBlurCSSIsCutToTheCorners(t *testing.T) {
	want := "window.mygo-backdrop-blur-12 { backdrop-filter: blur(24px); border-radius: 12px; }"
	if got := backdropBlurCSS(12); got != want {
		t.Fatalf("css %q, want %q", got, want)
	}
	if got := backdropBlurClass(-3); got != "mygo-backdrop-blur-0" {
		t.Fatalf("a negative radius gives class %q", got)
	}
}
