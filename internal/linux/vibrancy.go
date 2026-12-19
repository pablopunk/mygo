//go:build linux && !android && (amd64 || arm64)

package linux

import "fmt"

// Linux has no material of its own to show behind a window, but a Wayland
// compositor can blur what lies behind one: GTK 4.22 and later tell it
// where through ext-background-effect-v1, for each area whose CSS has a
// backdrop-filter blur. A transparent window that asks for a material
// (WindowOptions.Vibrancy) gets one, cut to its corners, so Hyprland, KWin
// and other compositors that speak the protocol blur what is behind it. The
// window still shows no material of its own (ShowsMaterial stays false):
// the blur has no tint, so the view keeps drawing its background, which
// may now be see-through.
//
// The compositor takes the client's area over its own rules: with the
// protocol, a window that asks for no blur gets none, whatever the user's
// compositor config says.

const (
	// backdropBlurGTKMinor is the GTK 4 minor version whose backdrop-filter
	// reaches the compositor; before it, the rule would only cost a blur of
	// nothing inside the window.
	backdropBlurGTKMinor = 22
	// backdropBlurRadius is the blur, in pixels, the CSS asks for. GTK hands
	// a backdrop blur to the compositor only from 20 pixels; the compositor
	// draws the blur its own settings say.
	backdropBlurRadius = 24
)

// backdropBlurApplies reports whether a window gets the compositor's blur
// for a material: only a transparent window shows what is behind it, and a
// flyout's popover is drawn by its parent's surface.
func backdropBlurApplies(material string, transparent, popover bool, minor uint32) bool {
	return material != "" && transparent && !popover && minor >= backdropBlurGTKMinor
}

// backdropBlurClass is the CSS class of a window whose blur is cut to
// corners of radius DIPs.
func backdropBlurClass(radius int) string {
	return fmt.Sprintf("mygo-backdrop-blur-%d", max(0, radius))
}

// backdropBlurCSS is the sheet of backdropBlurClass(radius). The window
// draws no background (mygo-transparent), so the filter blurs nothing in
// the window; GTK reports its rounded box to the compositor.
func backdropBlurCSS(radius int) string {
	return fmt.Sprintf("window.%s { backdrop-filter: blur(%dpx); border-radius: %dpx; }",
		backdropBlurClass(radius), backdropBlurRadius, max(0, radius))
}

// SetVibrancy asks the compositor to blur what is behind the window while
// material is set (see backdropBlurApplies).
func (w *window) SetVibrancy(material string) {
	if w.backdropBlur != "" {
		gtkWidgetRemoveCSSClass(w.win, cs(w.backdropBlur))
		w.backdropBlur = ""
	}
	if !backdropBlurApplies(material, w.opts.Transparent, w.popover, gtkMinor) {
		return
	}
	class := backdropBlurClass(w.opts.CornerRadius)
	styleOnce(backdropBlurCSS(w.opts.CornerRadius))
	gtkWidgetAddCSSClass(w.win, cs(class))
	w.backdropBlur = class
}
