package ui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

func bufferTester(value *TextBuffer, multiline bool) *Tester {
	return coreNewTester(func(c *context) { bufferInputBase(c, value, multiline).Fill().AutoFocus() }, 400, 140)
}

func TestBufferInputsEditComposeAndUndo(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		b := NewTextBuffer("A😀cafe")
		tt := bufferTester(b, multiline)
		c := tt.h.ime.Client
		c.ReplaceText(&TextInputRange{Start: 6, End: 7}, "é")
		tt.Frame()
		if b.String() != "A😀café" {
			t.Fatal("indexed replacement", b.String())
		}
		c.SetMarkedText(&TextInputRange{Start: 6, End: 7}, "😀", TextInputRange{Start: 2, End: 2})
		tt.Frame()
		if b.String() != "A😀caf" {
			t.Fatal("preedit in committed buffer", b.String())
		}
		var order platform.InputComposition
		order.End(c)
		order.Replace(c, nil, "e")
		tt.Frame()
		if b.String() != "A😀cafe" {
			t.Fatal("commit", b.String())
		}
		tt.Key(Cmd, KeyZ)
		if b.String() != "A😀café" {
			t.Fatal("composition undo", b.String())
		}
		tt.Key(Cmd, KeyZ)
		if b.String() != "A😀cafe" {
			t.Fatal("replacement undo", b.String())
		}
		tt.Key(Cmd|Shift, KeyZ)
		if b.String() != "A😀café" {
			t.Fatal("redo", b.String())
		}
		tt.rt.close()
	}
}

func TestBufferAreaNativeQueriesAndLineEditing(t *testing.T) {
	b := NewTextBuffer(strings.Repeat("line😀\n", 30000) + "tail")
	tt := bufferTester(b, true)
	defer tt.rt.close()
	ed := tt.rt.states[tt.rt.focused].editor
	if ed.buf.s != "" || !ed.buf.indexed {
		t.Fatal("buffer control materialized the document")
	}
	c := tt.h.ime.Client
	end := b.UTF16Len()
	c.ReplaceText(&TextInputRange{Start: end - 4, End: end}, "last\nnext")
	tt.Frame()
	if b.Snapshot().Line(30000) != "last" || b.Snapshot().Line(30001) != "next" {
		t.Fatal("newline indexes")
	}
	c.ReplaceText(&TextInputRange{Start: 0, End: 4}, "first")
	tt.Frame()
	if b.Snapshot().Line(0) != "first😀" || b.Snapshot().Line(20000) != "line😀" {
		t.Fatal("later paragraph positions")
	}
	query, r := c.TextForRange(TextInputRange{Start: b.UTF16Len() - 4, End: b.UTF16Len()})
	if query != "next" || r.End != b.UTF16Len() {
		t.Fatal("late document query", query, r)
	}
	tt.Key(Cmd, KeyA)
	tt.Key(0, KeyBackspace)
	if b.Len() != 0 || b.LineCount() != 1 {
		t.Fatal("delete all")
	}
	tt.Key(Cmd, KeyZ)
	if b.Snapshot().Line(0) != "first😀" {
		t.Fatal("large delete undo")
	}
}

func TestBufferInputBidiReplacementAndExternalChange(t *testing.T) {
	b := NewTextBuffer("abc אבג def")
	tt := bufferTester(b, true)
	defer tt.rt.close()
	ed := tt.rt.states[tt.rt.focused].editor
	ed.move(6, false)
	tt.Frame()
	for range 3 {
		tt.Key(Shift, KeyRight)
	}
	tt.Key(Cmd, KeyC)
	if tt.Clipboard() != "אב " {
		t.Fatal(tt.Clipboard())
	}
	tt.Type("X")
	if b.String() != "abc Xגdef" {
		t.Fatal("bidi replacement", b.String())
	}
	b.Replace(0, b.Len(), "external😀")
	tt.Frame()
	if ed.buf.n != b.Len() || len(ed.undo) != 0 {
		t.Fatal("external edit did not reset stale widget state")
	}
	tt.Key(0, KeyEnd)
	tt.Type("!")
	if b.String() != "external😀!" {
		t.Fatal("edit after external change", b.String())
	}
}

func TestBufferInputBindingSwapAndStringCompatibility(t *testing.T) {
	b := NewTextBuffer("buffer")
	s := "string"
	indexed := true
	tt := coreNewTester(func(c *context) {
		if indexed {
			coreTextInputBuffer(c, b).AutoFocus()
		} else {
			coreTextInput(c, &s).AutoFocus()
		}
	}, 300, 100)
	defer tt.rt.close()
	indexed = false
	tt.Frame()
	tt.Key(0, KeyEnd)
	tt.Type("!")
	if s != "string!" || b.String() != "buffer" {
		t.Fatal("binding swap changed the other document")
	}
}

// TestBufferSetSelectingPlacesTheCaretBeforeTheNextKey: a program puts text in
// for the user to continue, and a key typed before any frame edits it at the
// selection the program chose, not at the caret the old text had.
func TestBufferSetSelectingPlacesTheCaretBeforeTheNextKey(t *testing.T) {
	b := NewTextBuffer("")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.Frame()
	b.SetSelecting("quit Notes", 10, 10)
	tt.Type(" now")
	if b.String() != "quit Notes now" {
		t.Fatal("typing after SetSelecting", b.String())
	}
	b.SetSelecting("quit Slack", 0, 0)
	tt.Type("!")
	if b.String() != "!quit Slack" {
		t.Fatal("typing after SetSelecting at the start", b.String())
	}
}

// TestBufferSetSelectingHoldsOnFirstMount: an input made for a buffer that
// already asks for a selection takes it, not the end caret.
func TestBufferSetSelectingHoldsOnFirstMount(t *testing.T) {
	b := NewTextBuffer("")
	b.SetSelecting("hello", 0, 0)
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.Type("X")
	if b.String() != "Xhello" {
		t.Fatal("typing on a first mount after SetSelecting", b.String())
	}
}

// TestBufferEditingKeyAfterSetSelectingEditsTheNewText: an editing key, as
// Backspace, that comes right after SetSelecting and before any frame edits
// the new text at its selection; the buffer's load does not drop it.
func TestBufferEditingKeyAfterSetSelectingEditsTheNewText(t *testing.T) {
	b := NewTextBuffer("")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.Frame()
	b.SetSelecting("hello", 5, 5)
	tt.Key(0, KeyBackspace)
	if b.String() != "hell" {
		t.Fatal("Backspace after SetSelecting", b.String())
	}
}

// TestBufferKeysBatchedAfterSetSelectingEditTheNewText: a host write and the
// keys behind it, an editing key first, with no frame between them, edit the
// new text in order.
func TestBufferKeysBatchedAfterSetSelectingEditTheNewText(t *testing.T) {
	b := NewTextBuffer("draft")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.Frame()
	tt.Batch(func() {
		b.SetSelecting("quit Notes", 10, 10)
		tt.Key(0, KeyBackspace)
		tt.Type("s now")
	})
	if b.String() != "quit Notes now" {
		t.Fatal("batched keys after SetSelecting", b.String())
	}
}

// TestBufferArrowAfterSetSelectingMovesThroughTheNewText: an arrow right
// after a host write moves through the new text, not the layout of the text
// the last frame drew.
func TestBufferArrowAfterSetSelectingMovesThroughTheNewText(t *testing.T) {
	b := NewTextBuffer("a")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.Frame()
	tt.Batch(func() {
		b.SetSelecting("hello", 5, 5)
		tt.Key(0, KeyLeft)
		tt.Type("X")
	})
	if b.String() != "hellXo" {
		t.Fatal("Left then X after SetSelecting", b.String())
	}
}

// TestBufferPasteAfterSetSelectingIsApplied: an Edit menu Paste right after a
// host write pastes into the new text rather than being dropped by its load.
func TestBufferPasteAfterSetSelectingIsApplied(t *testing.T) {
	b := NewTextBuffer("")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.SetClipboard(" now")
	tt.Frame()
	tt.Batch(func() {
		b.SetSelecting("quit Notes", 10, 10)
		tt.Command("paste")
	})
	if b.String() != "quit Notes now" {
		t.Fatal("paste after SetSelecting", b.String())
	}
}

// TestBufferKeyCallbackSetSelectingThenEditingKey: an OnTextKey callback that
// writes the buffer and lets the key go on has the key edit the new text.
func TestBufferKeyCallbackSetSelectingThenEditingKey(t *testing.T) {
	b := NewTextBuffer("a")
	done := false
	tt := coreNewTester(func(c *context) {
		bufferInputBase(c, b, false).Fill().AutoFocus().OnTextKey(func(k TextKey) bool {
			if k.Key == KeyBackspace && !done {
				done = true
				b.SetSelecting("hello", 5, 5)
			}
			return false
		})
	}, 400, 140)
	defer tt.rt.close()
	tt.Frame()
	tt.Key(0, KeyBackspace)
	if b.String() != "hell" {
		t.Fatal("Backspace after a key callback's SetSelecting", b.String())
	}
}

// TestBufferContextMenuPasteAfterSetSelecting: Paste chosen from the text's
// own menu after a program's write pastes into the new text.
func TestBufferContextMenuPasteAfterSetSelecting(t *testing.T) {
	b := NewTextBuffer("")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.SetClipboard(" now")
	tt.Frame()
	tt.Key(0, KeyContextMenu)
	b.SetSelecting("quit Notes", 10, 10)
	if err := tt.ChooseMenuItem("Paste"); err != nil {
		t.Fatal(err)
	}
	if b.String() != "quit Notes now" {
		t.Fatal("context menu Paste after SetSelecting", b.String())
	}
}

// TestBufferAreaGrownByTheProgramTakesArrowsThroughTheNewLines: a text area
// whose buffer grows before a frame moves Down through the new paragraphs.
func TestBufferAreaGrownByTheProgramTakesArrowsThroughTheNewLines(t *testing.T) {
	b := NewTextBuffer("a")
	tt := bufferTester(b, true)
	defer tt.rt.close()
	tt.Frame()
	tt.Batch(func() {
		b.SetSelecting("a\nb\nc", 0, 0)
		tt.Key(0, KeyDown)
		tt.Type("X")
	})
	if b.String() != "a\nXb\nc" {
		t.Fatalf("Down then X after growing %q", b.String())
	}
}

// TestBufferAreaShrunkByTheProgramTakesAClickAtAnOldLine: a click where a
// paragraph the program removed used to be lands in the text that remains.
func TestBufferAreaShrunkByTheProgramTakesAClickAtAnOldLine(t *testing.T) {
	b := NewTextBuffer("a\nb\nc\nd\ne")
	tt := bufferTester(b, true)
	defer tt.rt.close()
	tt.Frame()
	tt.Batch(func() {
		b.SetSelecting("a", 1, 1)
		tt.Key(0, KeyEnd)
		tt.ClickAt(20, 120)
		tt.Type("Z")
	})
	if got := b.String(); got != "aZ" && got != "Za" {
		t.Fatalf("a click at an old line after shrinking left %q", got)
	}
}

// TestBufferClickAfterSetSelectingPlacesTheCaret: a click that is the first
// event after a program's write puts the caret where it lands in the new
// text, and the program's selection does not take it back.
func TestBufferClickAfterSetSelectingPlacesTheCaret(t *testing.T) {
	b := NewTextBuffer("")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.Frame()
	tt.Batch(func() {
		b.SetSelecting("hello", 5, 5)
		tt.ClickAt(1, 70)
		tt.Type("X")
	})
	if b.String() != "Xhello" {
		t.Fatal("typing after a click at the start", b.String())
	}
}

// TestBufferAccessSelectionAfterSetSelectingPlacesTheCaret: assistive
// technology's selection, as the first event after a program's write, is of
// the new text and holds for the text typed next.
func TestBufferAccessSelectionAfterSetSelectingPlacesTheCaret(t *testing.T) {
	b := NewTextBuffer("")
	tt := bufferTester(b, false)
	defer tt.rt.close()
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	field := accessNode(t, tt.h.access, platform.RoleTextField, "")
	tt.Batch(func() {
		b.SetSelecting("hello", 5, 5)
		tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: field.ID, Action: platform.AccessSelectText, From: 2, To: 2})
		tt.Type("X")
	})
	if b.String() != "heXllo" {
		t.Fatal("typing after an accessibility selection", b.String())
	}
}
