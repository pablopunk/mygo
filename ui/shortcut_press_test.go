package ui

import "testing"

// TestShortcutPressIgnoresAutoRepeat: a key held down acts once through
// ShortcutPress, however long its auto-repeat goes on, and acts again on
// the next press, even with the modifier never let go between the two.
// Shortcut still steps on every repeat.
func TestShortcutPressIgnoresAutoRepeat(t *testing.T) {
	presses, steps := 0, 0
	tt := coreNewTester(func(c *context) {
		if c.ShortcutPress(Ctrl, KeyEnter) {
			presses++
		}
		if c.Shortcut(0, KeyDown) {
			steps++
		}
	}, 300, 200)
	tt.HoldModifiers(Ctrl)
	tt.Key(Ctrl, KeyEnter)
	tt.KeyRepeat(Ctrl, KeyEnter)
	tt.KeyRepeat(Ctrl, KeyEnter)
	if presses != 1 {
		t.Fatalf("a held Ctrl+Enter pressed %d times; want 1", presses)
	}
	tt.Key(Ctrl, KeyEnter)
	if presses != 2 {
		t.Fatalf("a second Ctrl+Enter with Ctrl held pressed %d times in all; want 2", presses)
	}
	tt.HoldModifiers(0)
	tt.Key(0, KeyDown)
	tt.KeyRepeat(0, KeyDown)
	if steps != 2 {
		t.Fatalf("a held Down stepped %d times through Shortcut; want 2", steps)
	}
}
