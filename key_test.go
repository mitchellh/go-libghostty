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
// repeat is set.
type win32KeyCase struct {
	name         string
	release      bool
	repeat       bool
	key          Key
	mods         Mods
	consumedMods Mods
	utf8         string
	unshifted    rune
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
