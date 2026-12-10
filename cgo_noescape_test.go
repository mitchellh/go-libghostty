package libghostty

import (
	"strings"
	"testing"
)

// The tests in this file check the noescape and nocallback directives
// described in terminal_data.go. Without the directives, each call below
// allocates the value it passes to C. If an allocation test fails, a
// directive was probably removed, or a call was changed to use a C
// function that has none.

// TestTerminalGetNoAllocs checks that the getters called for every key,
// and a sample of the other getters that use terminal_get_noescape, do
// not allocate.
func TestTerminalGetNoAllocs(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	cases := []struct {
		name string
		fn   func() error
	}{
		{"Mode", func() error { _, err := term.Mode(ModeWin32Input); return err }},
		{"KittyKeyboardFlags", func() error { _, err := term.KittyKeyboardFlags(); return err }},
		{"ModifyOtherKeysState2", func() error { _, err := term.ModifyOtherKeysState2(); return err }},
		{"Cols", func() error { _, err := term.Cols(); return err }},
		{"CursorX", func() error { _, err := term.CursorX(); return err }},
		{"CursorVisible", func() error { _, err := term.CursorVisible(); return err }},
		{"ActiveScreen", func() error { _, err := term.ActiveScreen(); return err }},
		{"MouseShape", func() error { _, err := term.MouseShape(); return err }},
		{"MouseShiftCapture", func() error { _, _, err := term.MouseShiftCapture(); return err }},

		// A new terminal has no cursor color, so this takes the "no value"
		// path, which must not allocate either.
		{"ColorCursorUnset", func() error { _, err := term.ColorCursor(); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(100, func() {
				if err := tc.fn(); err != nil {
					t.Fatal(err)
				}
			})
			if allocs != 0 {
				t.Fatalf("expected zero allocations, got %v", allocs)
			}
		})
	}
}

// TestKeyEncoderNoAllocs checks the encoder and key event setters, and
// Encode. Encode returns a new slice, so it may allocate exactly once.
func TestKeyEncoderNoAllocs(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	setters := func() {
		if err := enc.SetFromTerminal(term); err != nil {
			t.Fatal(err)
		}
		if err := enc.SetOptionAsAlt(OptionAsAltTrue); err != nil {
			t.Fatal(err)
		}
		if err := enc.SetKittyFlags(KittyKeyDisabled); err != nil {
			t.Fatal(err)
		}
		if err := enc.SetBool(KeyEncoderOptWin32Input, false); err != nil {
			t.Fatal(err)
		}
		if err := ev.SetAction(KeyActionPress); err != nil {
			t.Fatal(err)
		}
		if err := ev.SetKey(KeyA); err != nil {
			t.Fatal(err)
		}
		if err := ev.SetMods(ModCtrl); err != nil {
			t.Fatal(err)
		}
		if err := ev.SetUTF8("a"); err != nil {
			t.Fatal(err)
		}
		if err := ev.SetUnshiftedCodepoint('a'); err != nil {
			t.Fatal(err)
		}
		if err := ev.SetWin32(KeyEventWin32{VirtualKey: 0x41, ScanCode: 0x1E, HasChar: true, Char: 'a'}); err != nil {
			t.Fatal(err)
		}
	}

	if allocs := testing.AllocsPerRun(100, setters); allocs != 0 {
		t.Fatalf("setters: expected zero allocations, got %v", allocs)
	}

	allocs := testing.AllocsPerRun(100, func() {
		out, err := enc.Encode(ev)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) == 0 {
			t.Fatal("no output")
		}
	})
	if allocs != 1 {
		t.Fatalf("Encode: expected one allocation, got %v", allocs)
	}
}

// TestNoCallbackWithLog calls every C function that has the nocallback
// directive, through each of its paths, while a Go log function is set.
// If a newer libghostty logs from one of these functions, the Go runtime
// stops the test binary here with "function marked with #cgo nocallback
// called back into Go". If that happens, read the function's code again
// and remove its directives.
func TestNoCallbackWithLog(t *testing.T) {
	if err := SysSetLog(func(SysLogLevel, string, string) {}); err != nil {
		t.Fatal(err)
	}
	defer SysSetLog(nil)

	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// Give the getters something other than the defaults to read.
	term.VTWrite([]byte("\x1b]0;title\x07\x1b]7;file:///tmp\x07\x1b[>1u\x1b[>4;2m\x1b[31mhi"))

	// The errors are ignored. Some getters report "no value" or
	// "unsupported", depending on the terminal state and the build
	// options. This test only checks that each call returns at all.
	_, _ = term.ActiveScreen()
	_, _ = term.Cols()
	_, _ = term.Rows()
	_, _ = term.ColorBackground()
	_, _ = term.ColorBackgroundDefault()
	_, _ = term.ColorCursor()
	_, _ = term.ColorCursorDefault()
	_, _ = term.ColorForeground()
	_, _ = term.ColorForegroundDefault()
	_, _ = term.ColorPalette()
	_, _ = term.ColorPaletteDefault()
	_, _ = term.ContinuationMaxBytes()
	_, _ = term.CursorAtPrompt()
	_, _ = term.CursorPendingWrap()
	_, _ = term.CursorSGRStyle()
	_, _ = term.CursorVisible()
	_, _ = term.CursorX()
	_, _ = term.CursorY()
	_, _ = term.HeightPx()
	_, _ = term.KittyClipboardWriteMaxBytes()
	_, _ = term.KittyImageMediumFile()
	_, _ = term.KittyImageMediumSharedMem()
	_, _ = term.KittyImageMediumTempFile()
	_, _ = term.KittyImageStorageLimit()
	_, _ = term.KittyKeyboardFlags()
	_, _ = term.Mode(ModeWin32Input)
	_, _ = term.Mode(Mode(0x7fff)) // not a mode: the invalid-value path
	_, _ = term.ModifyOtherKeysState2()
	_, _ = term.MouseShape()
	_, _, _ = term.MouseShiftCapture()
	_, _ = term.MouseTracking()
	_, _ = term.Pwd()
	_, _ = term.ScrollbackMaxBytes()
	_, _ = term.ScrollbackMaxLines()
	_, _ = term.ScrollbackRows()
	_, _ = term.Title()
	_, _ = term.TotalRows()
	_, _ = term.VTGround()
	_, _ = term.VTProcessingError()
	_, _ = term.ViewportActive()
	_, _ = term.WidthPx()

	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	for _, opt := range []KeyEncoderOption{
		KeyEncoderOptCursorKeyApplication,
		KeyEncoderOptKeypadKeyApplication,
		KeyEncoderOptIgnoreKeypadWithNumlock,
		KeyEncoderOptAltEscPrefix,
		KeyEncoderOptModifyOtherKeysState2,
		KeyEncoderOptBackarrowKeyMode,
		KeyEncoderOptWin32Input,
	} {
		_ = enc.SetBool(opt, true)
	}
	_ = enc.SetKittyFlags(KittyKeyAll)
	_ = enc.SetOptionAsAlt(OptionAsAltLeft)
	_ = enc.SetOptionAsAlt(OptionAsAlt(99)) // invalid enum value

	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()
	_ = ev.SetAction(KeyActionPress)
	_ = ev.SetKey(KeyA)
	_ = ev.SetMods(ModCtrl)
	_ = ev.SetUnshiftedCodepoint('a')

	// Short text fits in Encode's 128-byte buffer. The long text does
	// not, because each emoji becomes two Windows key records. It makes
	// Encode call libghostty a second time with a larger buffer.
	for _, text := range []string{"a", strings.Repeat("\U0001F600", 64)} {
		for _, kitty := range []KittyKeyFlags{KittyKeyDisabled, KittyKeyAll} {
			_ = enc.SetKittyFlags(kitty)
			_ = enc.SetBool(KeyEncoderOptWin32Input, true)
			if err := ev.SetUTF8(text); err != nil {
				t.Fatal(err)
			}
			if _, err := enc.Encode(ev); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// TestKeyEventWin32NoAllocs checks that SetWin32 and Win32 do not
// allocate. Both pass the C struct by value, so no Go pointer reaches C
// and they need no cgo directives. If this test fails, the struct or the
// C functions have probably started to take a pointer.
func TestKeyEventWin32NoAllocs(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	w := KeyEventWin32{VirtualKey: 0xBF, ScanCode: 0x2B, Extended: true, HasChar: true, Char: 0x1C}
	cases := []struct {
		name string
		fn   func()
	}{
		{"SetWin32", func() {
			if err := ev.SetWin32(w); err != nil {
				t.Fatal(err)
			}
		}},
		{"SetWin32Zero", func() {
			if err := ev.SetWin32(KeyEventWin32{}); err != nil {
				t.Fatal(err)
			}
		}},
		{"Win32", func() {
			if got := ev.Win32(); got.ScanCode == 0xFF {
				t.Fatal("unexpected scan code")
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if allocs := testing.AllocsPerRun(100, tc.fn); allocs != 0 {
				t.Fatalf("expected zero allocations, got %v", allocs)
			}
		})
	}
}
