package libghostty

// Key encoder — encodes key events into terminal escape sequences.
// Wraps the C APIs from key/encoder.h.

/*
#include <ghostty/vt.h>

// These two functions follow the rules for the noescape and nocallback
// directives described in terminal_data.go. Their libghostty source
// (src/terminal/c/key_encode.zig, and src/input/key_encode.zig with the
// files it imports) was read for every option and every kind of key:
//
//   - ghostty_key_encoder_set copies one option value from the pointer
//     into the encoder and returns.
//   - ghostty_key_encoder_encode writes into the caller's buffer, or only
//     counts the bytes it needs when the buffer is too small, and then
//     stores the length. It does not log or allocate.
//
// With the directives, SetBool, SetKittyFlags and SetOptionAsAlt do not
// allocate, and Encode allocates only the slice it returns.
//
// ghostty_key_encoder_set_from_terminal would also qualify, but it only
// takes handles, so it does not allocate without the directives either.
#cgo noescape ghostty_key_encoder_set
#cgo nocallback ghostty_key_encoder_set
#cgo noescape ghostty_key_encoder_encode
#cgo nocallback ghostty_key_encoder_encode
*/
import "C"

import "unsafe"

// KeyEncoder encodes key events into terminal escape sequences,
// supporting both legacy encoding and the Kitty Keyboard Protocol.
// It maintains mutable encoding options and is not safe for concurrent
// use.
//
// Basic usage:
//  1. Create an encoder with NewKeyEncoder.
//  2. Configure options with the Set* methods or SetFromTerminal.
//  3. Create key events, encode them with Encode, and free them.
//  4. Free the encoder with Close when done.
//
// The encoder is built to run for every key a user types. Its Set*
// methods and SetFromTerminal do not allocate. Neither do the [KeyEvent]
// setters, except that [KeyEvent.SetUTF8] keeps a copy of its text in
// memory owned by libghostty. Encode allocates only the slice it returns.
//
// C: GhosttyKeyEncoder
type KeyEncoder struct {
	ptr C.GhosttyKeyEncoder
}

// KittyKeyFlags is a bitmask of Kitty keyboard protocol flags.
// C: GhosttyKittyKeyFlags
type KittyKeyFlags uint8

const (
	// KittyKeyDisabled disables the Kitty keyboard protocol (all flags off).
	KittyKeyDisabled KittyKeyFlags = C.GHOSTTY_KITTY_KEY_DISABLED

	// KittyKeyDisambiguate enables disambiguating escape codes.
	KittyKeyDisambiguate KittyKeyFlags = C.GHOSTTY_KITTY_KEY_DISAMBIGUATE

	// KittyKeyReportEvents enables reporting key press and release events.
	KittyKeyReportEvents KittyKeyFlags = C.GHOSTTY_KITTY_KEY_REPORT_EVENTS

	// KittyKeyReportAlternates enables reporting alternate key codes.
	KittyKeyReportAlternates KittyKeyFlags = C.GHOSTTY_KITTY_KEY_REPORT_ALTERNATES

	// KittyKeyReportAll reports all key events including those normally
	// handled by the terminal.
	KittyKeyReportAll KittyKeyFlags = C.GHOSTTY_KITTY_KEY_REPORT_ALL

	// KittyKeyReportAssociated reports associated text with key events.
	KittyKeyReportAssociated KittyKeyFlags = C.GHOSTTY_KITTY_KEY_REPORT_ASSOCIATED

	// KittyKeyAll enables all Kitty keyboard protocol flags.
	KittyKeyAll KittyKeyFlags = C.GHOSTTY_KITTY_KEY_ALL
)

// OptionAsAlt determines whether the macOS "option" key is treated as
// "alt".
//
// C: GhosttyOptionAsAlt
type OptionAsAlt int

const (
	// OptionAsAltFalse means the option key is not treated as alt.
	OptionAsAltFalse OptionAsAlt = C.GHOSTTY_OPTION_AS_ALT_FALSE

	// OptionAsAltTrue means the option key is treated as alt.
	OptionAsAltTrue OptionAsAlt = C.GHOSTTY_OPTION_AS_ALT_TRUE

	// OptionAsAltLeft means only the left option key is treated as alt.
	OptionAsAltLeft OptionAsAlt = C.GHOSTTY_OPTION_AS_ALT_LEFT

	// OptionAsAltRight means only the right option key is treated as alt.
	OptionAsAltRight OptionAsAlt = C.GHOSTTY_OPTION_AS_ALT_RIGHT
)

// KeyEncoderOption identifies an encoder configuration option. Most take a
// bool and are set with [KeyEncoder.SetBool]. KeyEncoderOptKittyFlags and
// KeyEncoderOptMacOSOptionAsAlt have their own setters.
//
// C: GhosttyKeyEncoderOption
type KeyEncoderOption int

const (
	// KeyEncoderOptCursorKeyApplication sets DEC mode 1: cursor key
	// application mode (value: bool).
	KeyEncoderOptCursorKeyApplication KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_CURSOR_KEY_APPLICATION

	// KeyEncoderOptKeypadKeyApplication sets DEC mode 66: keypad key
	// application mode (value: bool).
	KeyEncoderOptKeypadKeyApplication KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_KEYPAD_KEY_APPLICATION

	// KeyEncoderOptIgnoreKeypadWithNumlock sets DEC mode 1035: ignore
	// keypad with numlock (value: bool).
	KeyEncoderOptIgnoreKeypadWithNumlock KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_IGNORE_KEYPAD_WITH_NUMLOCK

	// KeyEncoderOptAltEscPrefix sets DEC mode 1036: alt sends escape
	// prefix (value: bool).
	KeyEncoderOptAltEscPrefix KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_ALT_ESC_PREFIX

	// KeyEncoderOptModifyOtherKeysState2 sets xterm modifyOtherKeys
	// mode 2 (value: bool).
	KeyEncoderOptModifyOtherKeysState2 KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_MODIFY_OTHER_KEYS_STATE_2

	// KeyEncoderOptKittyFlags sets Kitty keyboard protocol flags
	// (value: KittyKeyFlags bitmask).
	KeyEncoderOptKittyFlags KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_KITTY_FLAGS

	// KeyEncoderOptMacOSOptionAsAlt sets the macOS option-as-alt
	// setting (value: OptionAsAlt).
	KeyEncoderOptMacOSOptionAsAlt KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_MACOS_OPTION_AS_ALT

	// KeyEncoderOptBackarrowKeyMode sets backarrow key mode (value: bool).
	// When false (default), backspace emits 0x7f; when true, 0x08.
	KeyEncoderOptBackarrowKeyMode KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_BACKARROW_KEY_MODE

	// KeyEncoderOptWin32Input encodes each key event as a Windows key
	// record (value: bool, default: false). A Windows console host reads
	// this format after it turns on [ModeWin32Input]. Each record is an
	// escape sequence of this form:
	//
	//	CSI Vk ; Sc ; Uc ; Kd ; Cs ; Rc _
	//
	// The [win32-input-mode specification] describes each field.
	//
	// [KeyEncoder.SetFromTerminal] resets this option to false, even when
	// the terminal has [ModeWin32Input] on, so set it again after each
	// call. The terminal can't make this choice on its own. A Windows
	// console keeps mode 9001 on for as long as it runs, but a program in
	// that console can still ask for plain bytes instead, by enabling
	// ENABLE_VIRTUAL_TERMINAL_INPUT.
	//
	// Kitty keyboard flags take precedence over this option. While any
	// Kitty flag is set, this option has no effect.
	//
	// Key releases produce records too, not only presses and repeats,
	// because the console host expects one for every release. Pass
	// release events to [KeyEncoder.Encode] and send what it returns.
	//
	// Some input is not sent as a record:
	//
	//   - Text that no single key typed, such as text from an input
	//     method, is written as plain UTF-8. So is text typed by a key
	//     that has no Windows key code.
	//   - A key event marked as composing produces no output.
	//
	// A character that takes two UTF-16 code units, such as most emoji,
	// is sent as two press records, one for each unit, as Windows does.
	//
	// A record's virtual key code, scan code and character depend on the
	// keyboard layout. The encoder derives them from the key event, which
	// gives the wrong values for some keys on some layouts. A program that
	// reads keys from Windows messages can pass the real values with
	// [KeyEvent.SetWin32].
	//
	// [win32-input-mode specification]: https://github.com/microsoft/terminal/blob/main/doc/specs/%234999%20-%20Improved%20keyboard%20handling%20in%20Conpty.md
	KeyEncoderOptWin32Input KeyEncoderOption = C.GHOSTTY_KEY_ENCODER_OPT_WIN32_INPUT
)

// NewKeyEncoder creates a new key encoder with default options.
// The encoder must be freed with Close when no longer needed.
func NewKeyEncoder() (*KeyEncoder, error) {
	var ptr C.GhosttyKeyEncoder
	if err := resultError(C.ghostty_key_encoder_new(nil, &ptr)); err != nil {
		return nil, err
	}
	return &KeyEncoder{ptr: ptr}, nil
}

// Close frees the underlying key encoder handle. After this call,
// the encoder must not be used, except that calling Close again is a
// safe no-op.
func (enc *KeyEncoder) Close() {
	if enc == nil || enc.ptr == nil {
		return
	}
	C.ghostty_key_encoder_free(enc.ptr)
	enc.ptr = nil
}

// SetBool sets a boolean encoder option. Use this for options that
// accept a bool value (most encoder options). It returns an error with
// result [ResultInvalidValue] for an option that takes another type.
func (enc *KeyEncoder) SetBool(opt KeyEncoderOption, val bool) error {
	// libghostty reads the value as the option's own type, and the option-as-alt
	// enum is wider than a bool. It can't detect the mismatch, so reject it here.
	switch opt {
	case KeyEncoderOptKittyFlags, KeyEncoderOptMacOSOptionAsAlt:
		return &Error{Result: ResultInvalidValue}
	}

	v := C.bool(val)
	return resultError(C.ghostty_key_encoder_set(enc.ptr, C.GhosttyKeyEncoderOption(opt), unsafe.Pointer(&v)))
}

// SetKittyFlags sets the Kitty keyboard protocol flags on the encoder.
func (enc *KeyEncoder) SetKittyFlags(flags KittyKeyFlags) error {
	v := C.GhosttyKittyKeyFlags(flags)
	return resultError(C.ghostty_key_encoder_set(enc.ptr, C.GHOSTTY_KEY_ENCODER_OPT_KITTY_FLAGS, unsafe.Pointer(&v)))
}

// SetOptionAsAlt sets the macOS option-as-alt behavior on the encoder.
func (enc *KeyEncoder) SetOptionAsAlt(val OptionAsAlt) error {
	v := C.GhosttyOptionAsAlt(val)
	return resultError(C.ghostty_key_encoder_set(enc.ptr, C.GHOSTTY_KEY_ENCODER_OPT_MACOS_OPTION_AS_ALT, unsafe.Pointer(&v)))
}

// SetFromTerminal reads the terminal's current modes and flags and
// applies them to the encoder's options, replacing any values set
// earlier. It sets cursor key application mode, keypad mode, alt escape
// prefix, backarrow key mode, ignore keypad with numlock,
// modifyOtherKeys state, and the Kitty keyboard protocol flags.
//
// Two options can't be read from the terminal, so SetFromTerminal resets
// them to their defaults. Set them again afterward if you need them:
//
//   - The macOS option-as-alt setting is reset to [OptionAsAltFalse].
//     Use [KeyEncoder.SetOptionAsAlt] to change it.
//   - [KeyEncoderOptWin32Input] is reset to false, even when the
//     terminal has [ModeWin32Input] on. Use [KeyEncoder.SetBool] to
//     change it.
//
// The caller must serialize access to both the encoder and the terminal
// during this call.
func (enc *KeyEncoder) SetFromTerminal(t *Terminal) error {
	return resultError(C.ghostty_key_encoder_set_from_terminal(enc.ptr, t.ptr))
}

// Encode encodes a key event into a terminal escape sequence and
// returns the result as a new byte slice. Some key events produce no
// output, such as pressing a modifier key on its own. For those, Encode
// returns a nil slice and a nil error.
//
// The returned slice is the only memory Encode allocates.
func (enc *KeyEncoder) Encode(event *KeyEvent) ([]byte, error) {
	// Most escape sequences fit in 128 bytes, so encode into a buffer on
	// the stack first. If the result is larger, libghostty reports the
	// size it needs, and the second call below encodes into a buffer of
	// that size.
	var buf [128]byte
	var outLen C.size_t
	result := C.ghostty_key_encoder_encode(
		enc.ptr,
		event.ptr,
		(*C.uint8_t)(unsafe.Pointer(&buf[0])),
		C.size_t(len(buf)),
		&outLen,
	)

	if result == C.GHOSTTY_SUCCESS {
		if outLen == 0 {
			return nil, nil
		}
		out := make([]byte, outLen)
		copy(out, buf[:outLen])
		return out, nil
	}

	if result == C.GHOSTTY_OUT_OF_SPACE {
		// outLen contains the required buffer size.
		dynBuf := make([]byte, outLen)
		var written C.size_t
		if err := resultError(C.ghostty_key_encoder_encode(
			enc.ptr,
			event.ptr,
			(*C.uint8_t)(unsafe.Pointer(&dynBuf[0])),
			outLen,
			&written,
		)); err != nil {
			return nil, err
		}
		if written == 0 {
			return nil, nil
		}
		return dynBuf[:written], nil
	}

	return nil, &Error{Result: Result(result)}
}
