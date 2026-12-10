package libghostty

import (
	"errors"
	"strings"
	"testing"
	"unsafe"
)

func TestKeyEventNewClose(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()
}

func TestKeyEventAction(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetAction(KeyActionPress)
	if got := ev.Action(); got != KeyActionPress {
		t.Fatalf("expected KeyActionPress, got %d", got)
	}

	ev.SetAction(KeyActionRelease)
	if got := ev.Action(); got != KeyActionRelease {
		t.Fatalf("expected KeyActionRelease, got %d", got)
	}
}

func TestKeyEventKey(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetKey(KeyA)
	if got := ev.Key(); got != KeyA {
		t.Fatalf("expected KeyA, got %d", got)
	}
}

func TestKeyEventMods(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetMods(ModCtrl | ModShift)
	if got := ev.Mods(); got != ModCtrl|ModShift {
		t.Fatalf("expected Ctrl|Shift, got %d", got)
	}
}

func TestKeyEventConsumedMods(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetConsumedMods(ModAlt)
	if got := ev.ConsumedMods(); got != ModAlt {
		t.Fatalf("expected ModAlt, got %d", got)
	}
}

func TestKeyEventComposing(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetComposing(true)
	if !ev.Composing() {
		t.Fatal("expected composing to be true")
	}

	ev.SetComposing(false)
	if ev.Composing() {
		t.Fatal("expected composing to be false")
	}
}

func TestKeyEventUTF8(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	// Default should be empty.
	if got := ev.UTF8(); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}

	text := "a"
	if err := ev.SetUTF8(text); err != nil {
		t.Fatal(err)
	}
	if got := ev.UTF8(); got != text {
		t.Fatalf("expected %q, got %q", text, got)
	}
}

func TestKeyEventUnshiftedCodepoint(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetUnshiftedCodepoint('a')
	if got := ev.UnshiftedCodepoint(); got != 'a' {
		t.Fatalf("expected 'a', got %c", got)
	}
}

func TestKeyEncoderNewClose(t *testing.T) {
	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
}

func TestKeyEncoderEncodeSimpleKey(t *testing.T) {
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

	// Encode 'a' key press with UTF-8 text.
	ev.SetAction(KeyActionPress)
	ev.SetKey(KeyA)
	ev.SetUTF8("a")

	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("expected non-empty output for 'a' key press")
	}
	if string(out) != "a" {
		t.Fatalf("expected 'a', got %q", string(out))
	}
}

func TestKeyEncoderEncodeArrowKey(t *testing.T) {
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

	// Arrow up should produce an escape sequence.
	ev.SetAction(KeyActionPress)
	ev.SetKey(KeyArrowUp)

	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("expected non-empty output for arrow up")
	}
	// Default mode: CSI A (\x1b[A)
	if string(out) != "\x1b[A" {
		t.Fatalf("expected \\x1b[A, got %q", string(out))
	}
}

func TestKeyEncoderSetFromTerminal(t *testing.T) {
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

	// Should not panic.
	enc.SetFromTerminal(term)

	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetAction(KeyActionPress)
	ev.SetKey(KeyA)
	ev.SetUTF8("a")

	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "a" {
		t.Fatalf("expected 'a', got %q", string(out))
	}
}

func TestKeyEncoderCursorKeyApplicationMode(t *testing.T) {
	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	// Enable cursor key application mode.
	enc.SetBool(KeyEncoderOptCursorKeyApplication, true)

	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetAction(KeyActionPress)
	ev.SetKey(KeyArrowUp)

	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	// Application mode: SS3 A (\x1bOA)
	if string(out) != "\x1bOA" {
		t.Fatalf("expected \\x1bOA in application mode, got %q", string(out))
	}
}

// TestKeyEventSetterErrors checks that setters report what libghostty rejects
// and leave the event unchanged.
func TestKeyEventSetterErrors(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	if err := ev.SetAction(KeyActionRepeat); err != nil {
		t.Fatal(err)
	}
	if err := ev.SetAction(KeyAction(99)); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
	if got := ev.Action(); got != KeyActionRepeat {
		t.Fatalf("expected rejected action to be ignored, got %d", got)
	}

	if err := ev.SetKey(Key(100000)); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
}

// TestKeyEventUTF8Clear checks that an empty string clears earlier text. It
// reaches C as a zero-length GhosttyString.
func TestKeyEventUTF8Clear(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	text := "é"
	if err := ev.SetUTF8(text); err != nil {
		t.Fatal(err)
	}
	if got := ev.UTF8(); got != text {
		t.Fatalf("expected %q, got %q", text, got)
	}
	if err := ev.SetUTF8(""); err != nil {
		t.Fatal(err)
	}
	if got := ev.UTF8(); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

// TestKeyEncoderSetterErrors checks that encoder options report invalid values.
func TestKeyEncoderSetterErrors(t *testing.T) {
	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	if err := enc.SetBool(KeyEncoderOptCursorKeyApplication, true); err != nil {
		t.Fatal(err)
	}
	if err := enc.SetKittyFlags(KittyKeyAll); err != nil {
		t.Fatal(err)
	}
	if err := enc.SetOptionAsAlt(OptionAsAltLeft); err != nil {
		t.Fatal(err)
	}
	if err := enc.SetOptionAsAlt(OptionAsAlt(99)); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
	if err := enc.SetBool(KeyEncoderOption(0), true); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value for the INVALID key, got %v", err)
	}
	if err := enc.SetBool(KeyEncoderOption(1000), true); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("expected unsupported for an unknown key, got %v", err)
	}
}

// TestKeyEventUTF8Copied checks that the event doesn't depend on the caller's
// string. libghostty keeps a pointer instead of copying, so a binding that
// handed it Go memory would see these bytes change, or be freed by the garbage
// collector. Mutating the backing array shows the same thing deterministically.
func TestKeyEventUTF8Copied(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	backing := []byte("hello")
	if err := ev.SetUTF8(unsafe.String(&backing[0], len(backing))); err != nil {
		t.Fatal(err)
	}
	backing[0] = 'X'
	if got := ev.UTF8(); got != "hello" {
		t.Fatalf("expected the event to keep its own copy, got %q", got)
	}

	// Replacing the text must release the old copy and use the new one.
	if err := ev.SetUTF8("second"); err != nil {
		t.Fatal(err)
	}
	if got := ev.UTF8(); got != "second" {
		t.Fatalf("expected replaced text, got %q", got)
	}
}

// TestKeyEncoderSetBoolWrongType checks that options wider than a bool are
// rejected rather than read past the end of the value.
func TestKeyEncoderSetBoolWrongType(t *testing.T) {
	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	for _, opt := range []KeyEncoderOption{KeyEncoderOptKittyFlags, KeyEncoderOptMacOSOptionAsAlt} {
		if err := enc.SetBool(opt, true); !errors.Is(err, ErrInvalidValue) {
			t.Errorf("option %d: expected invalid value, got %v", opt, err)
		}
	}
}

// win32KeyCase describes a key event and the output expected for it
// with KeyEncoderOptWin32Input on. A case is a press unless release or
// repeat is set. A zero win32 has the same effect as not setting it.
type win32KeyCase struct {
	name         string
	release      bool
	repeat       bool
	key          Key
	mods         Mods
	consumedMods Mods
	utf8         string
	unshifted    rune
	win32        KeyEventWin32
	want         string
}

// encodeWin32Case builds the key event that c describes and returns
// what enc encodes for it.
func encodeWin32Case(t *testing.T, enc *KeyEncoder, c win32KeyCase) string {
	t.Helper()
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	action := KeyActionPress
	if c.release {
		action = KeyActionRelease
	} else if c.repeat {
		action = KeyActionRepeat
	}
	ev.SetAction(action)
	ev.SetKey(c.key)
	ev.SetMods(c.mods)
	ev.SetConsumedMods(c.consumedMods)
	ev.SetUTF8(c.utf8)
	ev.SetUnshiftedCodepoint(c.unshifted)
	if err := ev.SetWin32(c.win32); err != nil {
		t.Fatal(err)
	}

	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// TestKeyEncoderWin32Input checks keys encoded as Windows key records.
// The expected output comes from ghostty's "win32: ..." tests in
// src/input/key_encode.zig and its C API test "encode: win32 input
// ctrl+enter". Unless a comment says otherwise, each record was captured
// from a real keyboard in a Windows 11 console window with a US layout.
func TestKeyEncoderWin32Input(t *testing.T) {
	cases := []win32KeyCase{
		// Legacy encoding sends Ctrl+Enter as CSI 27;5;13~, which the
		// Windows console host drops. A key record gets through.
		{name: "ctrl+enter press", key: KeyEnter, mods: ModCtrl, want: "\x1b[13;28;10;1;8;1_"},
		{name: "ctrl+enter release", release: true, key: KeyEnter, mods: ModCtrl, want: "\x1b[13;28;10;0;8;1_"},
		{name: "right ctrl+enter", key: KeyEnter, mods: ModCtrl | ModCtrlSide, want: "\x1b[13;28;10;1;4;1_"},
		{name: "enter", key: KeyEnter, utf8: "\r", want: "\x1b[13;28;13;1;0;1_"},
		{name: "enter release", release: true, key: KeyEnter, want: "\x1b[13;28;13;0;0;1_"},
		{name: "shift+enter", key: KeyEnter, mods: ModShift, want: "\x1b[13;28;13;1;16;1_"},
		{name: "numpad enter", key: KeyNumpadEnter, want: "\x1b[13;28;13;1;256;1_"},
		{name: "a", key: KeyA, utf8: "a", unshifted: 'a', want: "\x1b[65;30;97;1;0;1_"},
		{name: "a release", release: true, key: KeyA, unshifted: 'a', want: "\x1b[65;30;97;0;0;1_"},
		{name: "shift+a", key: KeyA, mods: ModShift, consumedMods: ModShift, utf8: "A", unshifted: 'a', want: "\x1b[65;30;65;1;16;1_"},
		{name: "ctrl+a", key: KeyA, mods: ModCtrl, unshifted: 'a', want: "\x1b[65;30;1;1;8;1_"},
		{name: "ctrl+a release", release: true, key: KeyA, mods: ModCtrl, unshifted: 'a', want: "\x1b[65;30;1;0;8;1_"},
		{name: "b repeat", repeat: true, key: KeyB, utf8: "b", unshifted: 'b', want: "\x1b[66;48;98;1;0;1_"},
		{name: "escape", key: KeyEscape, utf8: "\x1b", want: "\x1b[27;1;27;1;0;1_"},
		{name: "ctrl+backspace", key: KeyBackspace, mods: ModCtrl, want: "\x1b[8;14;127;1;8;1_"},
		{name: "tab", key: KeyTab, utf8: "\t", want: "\x1b[9;15;9;1;0;1_"},

		// Text that no single key typed is written as plain bytes.
		{name: "ime text", utf8: "日本語", want: "日本語"},
		{name: "ime text on enter", key: KeyEnter, utf8: "あ", want: "あ"},
		{name: "ime release", release: true, utf8: "日", want: ""},

		// Not captured. A character that takes two UTF-16 code units is
		// sent as two press records, one for each unit. The release
		// carries no character.
		{name: "astral press", key: KeyA, utf8: "😀", unshifted: 0x1F600, want: "\x1b[65;30;55357;1;0;1_\x1b[65;30;56832;1;0;1_"},
		{name: "astral release", release: true, key: KeyA, unshifted: 0x1F600, want: "\x1b[65;30;0;0;0;1_"},
	}

	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	// Treat Alt as Alt, as Windows does. With the default setting on
	// macOS, an Option key that types text is reported as AltGr instead.
	if err := enc.SetOptionAsAlt(OptionAsAltTrue); err != nil {
		t.Fatal(err)
	}
	if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
		t.Fatal(err)
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := encodeWin32Case(t, enc, c); got != c.want {
				t.Fatalf("expected %q, got %q", c.want, got)
			}
		})
	}
}

// TestKeyEncoderWin32InputComposing checks that a key pressed while an
// input method is composing writes nothing.
func TestKeyEncoderWin32InputComposing(t *testing.T) {
	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
		t.Fatal(err)
	}

	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()
	ev.SetAction(KeyActionPress)
	ev.SetKey(KeyA)
	ev.SetComposing(true)
	ev.SetUTF8("a")
	ev.SetUnshiftedCodepoint('a')

	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		t.Fatalf("expected no output while composing, got %q", out)
	}
}

// TestKeyEncoderWin32InputSetFromTerminal checks that SetFromTerminal
// turns the option off, even when the terminal has mode 9001 on, and
// that setting the option again afterward works.
func TestKeyEncoderWin32InputSetFromTerminal(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.VTWrite([]byte("\x1b[?9001h"))
	if on, err := term.Mode(ModeWin32Input); err != nil || !on {
		t.Fatalf("expected mode 9001 on, got %v, %v", on, err)
	}

	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	ctrlEnter := win32KeyCase{key: KeyEnter, mods: ModCtrl}
	record := "\x1b[13;28;10;1;8;1_"

	if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
		t.Fatal(err)
	}
	if got := encodeWin32Case(t, enc, ctrlEnter); got != record {
		t.Fatalf("expected %q before SetFromTerminal, got %q", record, got)
	}

	// With the option off, Ctrl+Enter uses legacy encoding again.
	if err := enc.SetFromTerminal(term); err != nil {
		t.Fatal(err)
	}
	legacy := "\x1b[27;5;13~"
	if got := encodeWin32Case(t, enc, ctrlEnter); got != legacy {
		t.Fatalf("expected legacy %q after SetFromTerminal, got %q", legacy, got)
	}

	// A caller sets the option again after each SetFromTerminal call.
	if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
		t.Fatal(err)
	}
	if got := encodeWin32Case(t, enc, ctrlEnter); got != record {
		t.Fatalf("expected %q after setting again, got %q", record, got)
	}
}

// TestKeyEncoderWin32InputKittyPrecedence checks that Kitty keyboard
// flags take precedence over the option. With a Kitty flag set, presses
// and releases encode the same with the option on as with it off.
func TestKeyEncoderWin32InputKittyPrecedence(t *testing.T) {
	off, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer off.Close()

	on, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer on.Close()
	if err := on.SetBool(KeyEncoderOptWin32Input, true); err != nil {
		t.Fatal(err)
	}

	flags := KittyKeyDisambiguate | KittyKeyReportEvents
	for _, enc := range []*KeyEncoder{off, on} {
		if err := enc.SetKittyFlags(flags); err != nil {
			t.Fatal(err)
		}
	}

	cases := []win32KeyCase{
		{name: "ctrl+enter", key: KeyEnter, mods: ModCtrl},
		{name: "ctrl+enter release", release: true, key: KeyEnter, mods: ModCtrl},
		{name: "a", key: KeyA, utf8: "a", unshifted: 'a'},
		{name: "a release", release: true, key: KeyA, unshifted: 'a'},
		{name: "ctrl+a", key: KeyA, mods: ModCtrl, unshifted: 'a'},
		{name: "escape", key: KeyEscape},
		{name: "arrow up", key: KeyArrowUp},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := encodeWin32Case(t, off, c)
			got := encodeWin32Case(t, on, c)
			if got != want {
				t.Fatalf("expected Kitty output %q, got %q", want, got)
			}
			if strings.HasSuffix(got, "_") {
				t.Fatalf("expected no win32 record with Kitty flags, got %q", got)
			}
		})
	}

	// Clearing the Kitty flags lets the option apply again.
	if err := on.SetKittyFlags(KittyKeyDisabled); err != nil {
		t.Fatal(err)
	}
	want := "\x1b[13;28;10;1;8;1_"
	if got := encodeWin32Case(t, on, cases[0]); got != want {
		t.Fatalf("expected %q with Kitty flags cleared, got %q", want, got)
	}
}

// TestKeyEventWin32 checks that SetWin32 stores each field and that Win32
// reads it back, and that the zero value clears what was set.
func TestKeyEventWin32(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	// A new event has no Windows data.
	if got := ev.Win32(); got != (KeyEventWin32{}) {
		t.Fatalf("new event: expected zero value, got %+v", got)
	}

	cases := []struct {
		name string
		w    KeyEventWin32
	}{
		{"virtual key", KeyEventWin32{VirtualKey: 0xBF}},
		{"scan code", KeyEventWin32{ScanCode: 0x2B}},
		{"extended", KeyEventWin32{Extended: true}},
		{"has char zero", KeyEventWin32{HasChar: true}},
		{"char without flag", KeyEventWin32{Char: 'x'}},
		{"char", KeyEventWin32{HasChar: true, Char: 0x1C}},
		{"max codes", KeyEventWin32{VirtualKey: 0xFF, ScanCode: 0xFF, HasChar: true, Char: 0xFFFF}},
		{"all", KeyEventWin32{VirtualKey: 0x11, ScanCode: 0x1D, Extended: true, HasChar: true, Char: 0xD83D}},
		{"zero", KeyEventWin32{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ev.SetWin32(c.w); err != nil {
				t.Fatal(err)
			}
			if got := ev.Win32(); got != c.w {
				t.Fatalf("expected %+v, got %+v", c.w, got)
			}
		})
	}

	// Each set replaces every field, so setting the zero value after
	// values were set clears all of them.
	full := KeyEventWin32{VirtualKey: 0xBA, ScanCode: 0x1A, Extended: true, HasChar: true, Char: 'ü'}
	if err := ev.SetWin32(full); err != nil {
		t.Fatal(err)
	}
	if err := ev.SetWin32(KeyEventWin32{ScanCode: 0x10}); err != nil {
		t.Fatal(err)
	}
	if got, want := ev.Win32(), (KeyEventWin32{ScanCode: 0x10}); got != want {
		t.Fatalf("after a partial set: expected %+v, got %+v", want, got)
	}
	if err := ev.SetWin32(full); err != nil {
		t.Fatal(err)
	}
	if err := ev.SetWin32(KeyEventWin32{}); err != nil {
		t.Fatal(err)
	}
	if got := ev.Win32(); got != (KeyEventWin32{}) {
		t.Fatalf("after clearing: expected zero value, got %+v", got)
	}
}

// TestKeyEventWin32Closed checks that SetWin32 returns an error for a
// closed event, and that Win32 returns the zero value. A closed event is
// the only way to make SetWin32 fail from Go, because the uint8 codes can
// never exceed the range that libghostty accepts.
func TestKeyEventWin32Closed(t *testing.T) {
	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	ev.Close()

	if err := ev.SetWin32(KeyEventWin32{VirtualKey: 0x41}); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
	if got := ev.Win32(); got != (KeyEventWin32{}) {
		t.Fatalf("expected zero value, got %+v", got)
	}
}

// TestKeyEncoderWin32KeyData checks that a key with Windows data is
// encoded with the given virtual key code, scan code and character, and
// that the same key without the data gets the derived record.
//
// The records with data come from ghostty's test "win32: Windows key
// data" in src/input/key_encode.zig, which read them from Windows 11's
// layout tables. The derived records come from that test's comments and
// from its test "win32: punctuation on other layouts".
func TestKeyEncoderWin32KeyData(t *testing.T) {
	cases := []struct {
		win32KeyCase

		// derived is the record for the same key without win32.
		derived string
	}{
		// German "ü", where US has "[". Its code is VK_OEM_1, but the
		// encoder derives VK_OEM_4.
		{win32KeyCase{
			name: "german ü", key: KeyBracketLeft, utf8: "ü", unshifted: 'ü',
			win32: KeyEventWin32{VirtualKey: 0xBA, ScanCode: 0x1A, HasChar: true, Char: 'ü'},
			want:  "\x1b[186;26;252;1;0;1_",
		}, "\x1b[219;26;252;1;0;1_"},
		{win32KeyCase{
			name: "german ctrl+ü", key: KeyBracketLeft, mods: ModCtrl, unshifted: 'ü',
			win32: KeyEventWin32{VirtualKey: 0xBA, ScanCode: 0x1A, HasChar: true, Char: 0x1B},
			want:  "\x1b[186;26;27;1;8;1_",
		}, "\x1b[219;26;27;1;8;1_"},
		// German Ctrl with "#", where US has "\".
		{win32KeyCase{
			name: "german ctrl+#", key: KeyBackslash, mods: ModCtrl, unshifted: '#',
			win32: KeyEventWin32{VirtualKey: 0xBF, ScanCode: 0x2B, HasChar: true, Char: 0x1C},
			want:  "\x1b[191;43;28;1;8;1_",
		}, "\x1b[220;43;28;1;8;1_"},
		// German Ctrl with "<" types nothing. Char is zero, and HasChar
		// says that zero is the real value.
		{win32KeyCase{
			name: "german ctrl+<", key: KeyIntlBackslash, mods: ModCtrl, unshifted: '<',
			win32: KeyEventWin32{VirtualKey: 0xE2, ScanCode: 0x56, HasChar: true},
			want:  "\x1b[226;86;0;1;8;1_",
		}, "\x1b[226;86;28;1;8;1_"},
		// Spanish Ctrl+Shift with "'", where US has "-". Its code is
		// VK_OEM_4, not VK_OEM_MINUS.
		{win32KeyCase{
			name: "spanish ctrl+shift+'", key: KeyMinus, mods: ModCtrl | ModShift, unshifted: '\'',
			win32: KeyEventWin32{VirtualKey: 0xDB, ScanCode: 0x0C, HasChar: true},
			want:  "\x1b[219;12;0;1;24;1_",
		}, "\x1b[189;12;0;1;24;1_"},
		// Swedish Ctrl with "-" types 0x1F, the reverse of US.
		{win32KeyCase{
			name: "swedish ctrl+-", key: KeySlash, mods: ModCtrl, unshifted: '-',
			win32: KeyEventWin32{VirtualKey: 0xBD, ScanCode: 0x35, HasChar: true, Char: 0x1F},
			want:  "\x1b[189;53;31;1;8;1_",
		}, "\x1b[189;53;0;1;8;1_"},
		// The same key with only the character set.
		{win32KeyCase{
			name: "swedish ctrl+- char only", key: KeySlash, mods: ModCtrl, unshifted: '-',
			win32: KeyEventWin32{HasChar: true, Char: 0x1F},
			want:  "\x1b[189;53;31;1;8;1_",
		}, "\x1b[189;53;0;1;8;1_"},
		// Japanese Ctrl with "@", where US has "[", types nothing.
		{win32KeyCase{
			name: "japanese ctrl+@", key: KeyBracketLeft, mods: ModCtrl, unshifted: '@',
			win32: KeyEventWin32{VirtualKey: 0xC0, ScanCode: 0x1A, HasChar: true},
			want:  "\x1b[192;26;0;1;8;1_",
		}, "\x1b[219;26;27;1;8;1_"},

		// German Y is where US has Z. A program that names keys by
		// virtual key code reports it as KeyY, whose US scan code is
		// 0x15. The real scan code makes the record right.
		{win32KeyCase{
			name: "german y", key: KeyY, utf8: "y", unshifted: 'y',
			win32: KeyEventWin32{ScanCode: 0x2C},
			want:  "\x1b[89;44;121;1;0;1_",
		}, "\x1b[89;21;121;1;0;1_"},
		// German Ctrl+Z, where US has Y, with no unshifted codepoint and
		// only the virtual key code set. The encoder also uses the code
		// to derive the Ctrl character.
		{win32KeyCase{
			name: "german ctrl+z vk only", key: KeyY, mods: ModCtrl,
			win32: KeyEventWin32{VirtualKey: 0x5A},
			want:  "\x1b[90;21;26;1;8;1_",
		}, "\x1b[89;21;25;1;8;1_"},

		// Extended sets the record's extended key flag (256).
		{win32KeyCase{
			name: "right ctrl", key: KeyControlRight, mods: ModCtrl | ModCtrlSide,
			win32: KeyEventWin32{VirtualKey: 0x11, ScanCode: 0x1D, Extended: true, HasChar: true},
			want:  "\x1b[17;29;0;1;260;1_",
		}, "\x1b[17;29;0;1;260;1_"},
		// Extended is ignored without a scan code.
		{win32KeyCase{
			name: "extended alone", key: KeyA, utf8: "a", unshifted: 'a',
			win32: KeyEventWin32{Extended: true},
			want:  "\x1b[65;30;97;1;0;1_",
		}, "\x1b[65;30;97;1;0;1_"},
		// Ctrl+Pause, which Windows reports as VK_CANCEL, extended.
		{win32KeyCase{
			name: "ctrl+break", key: KeyPause, mods: ModCtrl,
			win32: KeyEventWin32{VirtualKey: 0x03, ScanCode: 0x46, Extended: true, HasChar: true, Char: 0x03},
			want:  "\x1b[3;70;3;1;264;1_",
		}, "\x1b[3;70;3;1;264;1_"},

		// A release with no character gets a derived one.
		{win32KeyCase{
			name: "german ü release", release: true, key: KeyBracketLeft, unshifted: 'ü',
			win32: KeyEventWin32{VirtualKey: 0xBA, ScanCode: 0x1A},
			want:  "\x1b[186;26;252;0;0;1_",
		}, "\x1b[219;26;252;0;0;1_"},
		// An unidentified key gets a record when it has a virtual key
		// code. Without one, its text is sent as plain text.
		{win32KeyCase{
			name: "unidentified key", utf8: "a",
			win32: KeyEventWin32{VirtualKey: 0x41, ScanCode: 0x1E, HasChar: true, Char: 'a'},
			want:  "\x1b[65;30;97;1;0;1_",
		}, "a"},
		// VK_PROCESSKEY means an input method handled the key, so its
		// text is sent as plain text. Without the code, the encoder sends
		// a record for the A key with the text as its character.
		{win32KeyCase{
			name: "input method key", key: KeyA, utf8: "あ", unshifted: 'a',
			win32: KeyEventWin32{VirtualKey: 0xE5, ScanCode: 0x1E},
			want:  "あ",
		}, "\x1b[65;30;12354;1;0;1_"},
		// A character that needs two UTF-16 units is sent as two records.
		{win32KeyCase{
			name: "astral", key: KeyA, utf8: "😀", unshifted: 'a',
			win32: KeyEventWin32{VirtualKey: 0x41, ScanCode: 0x1E, HasChar: true, Char: 0xD83D},
			want:  "\x1b[65;30;55357;1;0;1_\x1b[65;30;56832;1;0;1_",
		}, "\x1b[65;30;55357;1;0;1_\x1b[65;30;56832;1;0;1_"},
	}

	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	if err := enc.SetOptionAsAlt(OptionAsAltTrue); err != nil {
		t.Fatal(err)
	}
	if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
		t.Fatal(err)
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := encodeWin32Case(t, enc, c.win32KeyCase); got != c.want {
				t.Errorf("with key data: expected %q, got %q", c.want, got)
			}
			without := c.win32KeyCase
			without.win32 = KeyEventWin32{}
			if got := encodeWin32Case(t, enc, without); got != c.derived {
				t.Errorf("without key data: expected %q, got %q", c.derived, got)
			}
		})
	}
}

// TestKeyEncoderWin32KeyDataIgnored checks that only the Windows key
// record encoding uses the key data. The other encodings give the same
// output with or without it.
func TestKeyEncoderWin32KeyDataIgnored(t *testing.T) {
	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	// German Ctrl with "#", with data that would change a key record.
	c := win32KeyCase{
		key: KeyBackslash, mods: ModCtrl, unshifted: '#',
		win32: KeyEventWin32{VirtualKey: 0xBF, ScanCode: 0x2B, HasChar: true, Char: 0x1C},
	}
	without := c
	without.win32 = KeyEventWin32{}

	for _, flags := range []KittyKeyFlags{KittyKeyDisabled, KittyKeyAll} {
		if err := enc.SetKittyFlags(flags); err != nil {
			t.Fatal(err)
		}
		want := encodeWin32Case(t, enc, without)
		if got := encodeWin32Case(t, enc, c); got != want {
			t.Errorf("kitty flags %d: expected %q, got %q", flags, want, got)
		}
	}
}

// TestKeyEncoderWin32KeyDataReuse checks one event reused for several
// keys, as an application would use it. Windows data set for one key
// remains on the event until it is set again, so a key with no data must
// clear it with the zero value.
func TestKeyEncoderWin32KeyDataReuse(t *testing.T) {
	enc, err := NewKeyEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
		t.Fatal(err)
	}

	ev, err := NewKeyEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	// typeKey fills in the event for one key and encodes it.
	typeKey := func(key Key, mods Mods, utf8 string, unshifted rune, w KeyEventWin32) string {
		t.Helper()
		for _, err := range []error{
			ev.SetAction(KeyActionPress),
			ev.SetKey(key),
			ev.SetMods(mods),
			ev.SetUTF8(utf8),
			ev.SetUnshiftedCodepoint(unshifted),
			ev.SetWin32(w),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
		out, err := enc.Encode(ev)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}

	// German Ctrl with "#", with its Windows data.
	hash := KeyEventWin32{VirtualKey: 0xBF, ScanCode: 0x2B, HasChar: true, Char: 0x1C}
	if got, want := typeKey(KeyBackslash, ModCtrl, "", '#', hash), "\x1b[191;43;28;1;8;1_"; got != want {
		t.Fatalf("first key: expected %q, got %q", want, got)
	}

	// The next key has no Windows data, so the data is cleared. The
	// record is the derived one for "a", with none of the first key's
	// values.
	if got, want := typeKey(KeyA, 0, "a", 'a', KeyEventWin32{}), "\x1b[65;30;97;1;0;1_"; got != want {
		t.Fatalf("second key: expected %q, got %q", want, got)
	}
	if got := ev.Win32(); got != (KeyEventWin32{}) {
		t.Fatalf("expected the data cleared, got %+v", got)
	}

	// Without the clear, the first key's values would have been used for
	// the second key.
	if err := ev.SetWin32(hash); err != nil {
		t.Fatal(err)
	}
	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(out), "\x1b[191;43;28;1;0;1_"; got != want {
		t.Fatalf("stale data: expected %q, got %q", want, got)
	}
}
