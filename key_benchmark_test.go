package libghostty

import "testing"

// The benchmarks in this file cover the calls an application makes for
// every key a user types: a few terminal getters, the key encoder and key
// event setters, and Encode. Run them with -benchmem. The most important
// number is allocs/op, because every allocation is paid on each key and
// again later by the garbage collector.

// These variables hold benchmark results, so that the compiler cannot
// remove the calls being measured.
var (
	keyBenchSinkBool  bool
	keyBenchSinkFlags KittyKeyFlags
	keyBenchSinkU16   uint16
	keyBenchSinkBytes []byte
	keyBenchSinkWin32 KeyEventWin32
)

// keyBenchWin32A is the Windows data for the A key on a US keyboard. An
// application on Windows sets data like this for every key.
var keyBenchWin32A = KeyEventWin32{
	VirtualKey: 0x41,
	ScanCode:   0x1E,
	HasChar:    true,
	Char:       'a',
}

// newKeyBenchmarkTerminal creates a small terminal with no scrollback.
func newKeyBenchmarkTerminal(b *testing.B) *Terminal {
	b.Helper()
	term, err := NewTerminal(WithSize(80, 24), WithMaxScrollbackLines(0))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(term.Close)
	return term
}

// newKeyBenchmarkEncoder creates a key encoder that is closed when the
// benchmark ends.
func newKeyBenchmarkEncoder(b *testing.B) *KeyEncoder {
	b.Helper()
	enc, err := NewKeyEncoder()
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(enc.Close)
	return enc
}

// newKeyBenchmarkEvent creates a key event that is closed when the
// benchmark ends.
func newKeyBenchmarkEvent(b *testing.B) *KeyEvent {
	b.Helper()
	ev, err := NewKeyEvent()
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(ev.Close)
	return ev
}

// BenchmarkTerminalGet measures getters that return a single value.
// Applications call Mode, KittyKeyboardFlags and ModifyOtherKeysState2
// for each key. Cols and CursorVisible represent the other getters.
func BenchmarkTerminalGet(b *testing.B) {
	b.Run("Mode", func(b *testing.B) {
		term := newKeyBenchmarkTerminal(b)
		b.ReportAllocs()
		for b.Loop() {
			v, err := term.Mode(ModeWin32Input)
			if err != nil {
				b.Fatal(err)
			}
			keyBenchSinkBool = v
		}
	})

	b.Run("KittyKeyboardFlags", func(b *testing.B) {
		term := newKeyBenchmarkTerminal(b)
		b.ReportAllocs()
		for b.Loop() {
			v, err := term.KittyKeyboardFlags()
			if err != nil {
				b.Fatal(err)
			}
			keyBenchSinkFlags = v
		}
	})

	b.Run("ModifyOtherKeysState2", func(b *testing.B) {
		term := newKeyBenchmarkTerminal(b)
		b.ReportAllocs()
		for b.Loop() {
			v, err := term.ModifyOtherKeysState2()
			if err != nil {
				b.Fatal(err)
			}
			keyBenchSinkBool = v
		}
	})

	b.Run("Cols", func(b *testing.B) {
		term := newKeyBenchmarkTerminal(b)
		b.ReportAllocs()
		for b.Loop() {
			v, err := term.Cols()
			if err != nil {
				b.Fatal(err)
			}
			keyBenchSinkU16 = v
		}
	})

	b.Run("CursorVisible", func(b *testing.B) {
		term := newKeyBenchmarkTerminal(b)
		b.ReportAllocs()
		for b.Loop() {
			v, err := term.CursorVisible()
			if err != nil {
				b.Fatal(err)
			}
			keyBenchSinkBool = v
		}
	})
}

// BenchmarkKeyEncoderSet measures the key encoder option setters.
func BenchmarkKeyEncoderSet(b *testing.B) {
	b.Run("FromTerminal", func(b *testing.B) {
		term := newKeyBenchmarkTerminal(b)
		enc := newKeyBenchmarkEncoder(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := enc.SetFromTerminal(term); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("OptionAsAlt", func(b *testing.B) {
		enc := newKeyBenchmarkEncoder(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := enc.SetOptionAsAlt(OptionAsAltTrue); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Bool", func(b *testing.B) {
		enc := newKeyBenchmarkEncoder(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("KittyFlags", func(b *testing.B) {
		enc := newKeyBenchmarkEncoder(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := enc.SetKittyFlags(KittyKeyDisambiguate); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkKeyEventSet measures the key event setters one at a time.
func BenchmarkKeyEventSet(b *testing.B) {
	b.Run("Action", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetAction(KeyActionPress); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Key", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetKey(KeyA); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Mods", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetMods(ModCtrl); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ConsumedMods", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetConsumedMods(0); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Composing", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetComposing(false); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("UTF8", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetUTF8("a"); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("UnshiftedCodepoint", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetUnshiftedCodepoint('a'); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Win32", func(b *testing.B) {
		ev := newKeyBenchmarkEvent(b)
		b.ReportAllocs()
		for b.Loop() {
			if err := ev.SetWin32(keyBenchWin32A); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkKeyEventWin32 measures the Win32 getter, which returns a
// struct by value and must not allocate.
func BenchmarkKeyEventWin32(b *testing.B) {
	ev := newKeyBenchmarkEvent(b)
	if err := ev.SetWin32(keyBenchWin32A); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		keyBenchSinkWin32 = ev.Win32()
	}
}

// BenchmarkKeyEncoderEncode measures Encode in each encoding: legacy,
// Kitty, and Windows key records. Encode returns a new slice, so each
// call is expected to allocate once.
func BenchmarkKeyEncoderEncode(b *testing.B) {
	cases := []struct {
		name  string
		setup func(*KeyEncoder) error
		mods  Mods
		win32 KeyEventWin32
	}{
		{"Legacy", func(*KeyEncoder) error { return nil }, 0, KeyEventWin32{}},
		{"LegacyCtrl", func(*KeyEncoder) error { return nil }, ModCtrl, KeyEventWin32{}},
		{"Kitty", func(enc *KeyEncoder) error { return enc.SetKittyFlags(KittyKeyAll) }, ModCtrl, KeyEventWin32{}},
		{"Win32", func(enc *KeyEncoder) error { return enc.SetBool(KeyEncoderOptWin32Input, true) }, 0, KeyEventWin32{}},
		{"Win32KeyData", func(enc *KeyEncoder) error { return enc.SetBool(KeyEncoderOptWin32Input, true) }, 0, keyBenchWin32A},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			enc := newKeyBenchmarkEncoder(b)
			if err := tc.setup(enc); err != nil {
				b.Fatal(err)
			}
			ev := newKeyBenchmarkEvent(b)
			if err := ev.SetAction(KeyActionPress); err != nil {
				b.Fatal(err)
			}
			if err := ev.SetKey(KeyA); err != nil {
				b.Fatal(err)
			}
			if err := ev.SetMods(tc.mods); err != nil {
				b.Fatal(err)
			}
			if err := ev.SetUTF8("a"); err != nil {
				b.Fatal(err)
			}
			if err := ev.SetUnshiftedCodepoint('a'); err != nil {
				b.Fatal(err)
			}
			if err := ev.SetWin32(tc.win32); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				out, err := enc.Encode(ev)
				if err != nil {
					b.Fatal(err)
				}
				if len(out) == 0 {
					b.Fatal("no output")
				}
				keyBenchSinkBytes = out
			}
		})
	}
}

// BenchmarkTypedKey measures everything an application does for one
// key: it reads the terminal state it needs, configures the encoder from
// the terminal, fills in the key event, and encodes it. It also sets
// Windows key data, as an application on Windows does for every key. Only
// the Windows key record encoding uses the data, but setting it costs the
// same in every encoding.
func BenchmarkTypedKey(b *testing.B) {
	term := newKeyBenchmarkTerminal(b)
	enc := newKeyBenchmarkEncoder(b)
	ev := newKeyBenchmarkEvent(b)
	b.ReportAllocs()
	for b.Loop() {
		win32, err := term.Mode(ModeWin32Input)
		if err != nil {
			b.Fatal(err)
		}
		flags, err := term.KittyKeyboardFlags()
		if err != nil {
			b.Fatal(err)
		}
		mok2, err := term.ModifyOtherKeysState2()
		if err != nil {
			b.Fatal(err)
		}
		if err := enc.SetFromTerminal(term); err != nil {
			b.Fatal(err)
		}
		if err := enc.SetOptionAsAlt(OptionAsAltFalse); err != nil {
			b.Fatal(err)
		}
		if win32 && flags == 0 && !mok2 {
			if err := enc.SetBool(KeyEncoderOptWin32Input, true); err != nil {
				b.Fatal(err)
			}
		}
		if err := ev.SetAction(KeyActionPress); err != nil {
			b.Fatal(err)
		}
		if err := ev.SetKey(KeyA); err != nil {
			b.Fatal(err)
		}
		if err := ev.SetMods(0); err != nil {
			b.Fatal(err)
		}
		if err := ev.SetConsumedMods(0); err != nil {
			b.Fatal(err)
		}
		if err := ev.SetComposing(false); err != nil {
			b.Fatal(err)
		}
		if err := ev.SetUTF8("a"); err != nil {
			b.Fatal(err)
		}
		if err := ev.SetUnshiftedCodepoint('a'); err != nil {
			b.Fatal(err)
		}
		if err := ev.SetWin32(keyBenchWin32A); err != nil {
			b.Fatal(err)
		}
		out, err := enc.Encode(ev)
		if err != nil {
			b.Fatal(err)
		}
		keyBenchSinkBytes = out
	}
}
