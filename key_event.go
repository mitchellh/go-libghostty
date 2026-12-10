package libghostty

// Key event representation and manipulation.
// Wraps the C APIs from key/event.h.

/*
#include <ghostty/vt.h>
*/
import "C"

import "unsafe"

// KeyEvent is an opaque handle representing a keyboard input event
// containing information about the physical key pressed, modifiers,
// and generated text. It is mutable and reusable, but not safe for
// concurrent use.
//
// C: GhosttyKeyEvent
type KeyEvent struct {
	ptr C.GhosttyKeyEvent

	// utf8 is the C-owned copy of the text passed to [KeyEvent.SetUTF8], and
	// utf8Len is its size. libghostty keeps a pointer to the text rather than
	// copying it. C may not hold a Go pointer after a call returns, and the
	// garbage collector can't see that reference, so the bytes live here until
	// the text is replaced or the event is closed.
	utf8    unsafe.Pointer
	utf8Len uintptr
}

// KeyAction represents the type of keyboard input event (press, release,
// or repeat).
//
// C: GhosttyKeyAction
type KeyAction int

const (
	// KeyActionRelease indicates a key was released.
	KeyActionRelease KeyAction = C.GHOSTTY_KEY_ACTION_RELEASE

	// KeyActionPress indicates a key was pressed.
	KeyActionPress KeyAction = C.GHOSTTY_KEY_ACTION_PRESS

	// KeyActionRepeat indicates a key is being held down (repeat).
	KeyActionRepeat KeyAction = C.GHOSTTY_KEY_ACTION_REPEAT
)

// Mods is a bitmask representing keyboard modifier keys.
// Use the Mods* constants to test and set individual modifiers.
//
// C: GhosttyMods
type Mods uint16

const (
	// ModShift indicates the Shift key is pressed.
	ModShift Mods = C.GHOSTTY_MODS_SHIFT

	// ModCtrl indicates the Control key is pressed.
	ModCtrl Mods = C.GHOSTTY_MODS_CTRL

	// ModAlt indicates the Alt/Option key is pressed.
	ModAlt Mods = C.GHOSTTY_MODS_ALT

	// ModSuper indicates the Super/Command/Windows key is pressed.
	ModSuper Mods = C.GHOSTTY_MODS_SUPER

	// ModCapsLock indicates Caps Lock is active.
	ModCapsLock Mods = C.GHOSTTY_MODS_CAPS_LOCK

	// ModNumLock indicates Num Lock is active.
	ModNumLock Mods = C.GHOSTTY_MODS_NUM_LOCK

	// ModShiftSide indicates right Shift is pressed (0 = left, 1 = right).
	// Only meaningful when ModShift is set.
	ModShiftSide Mods = C.GHOSTTY_MODS_SHIFT_SIDE

	// ModCtrlSide indicates right Ctrl is pressed (0 = left, 1 = right).
	// Only meaningful when ModCtrl is set.
	ModCtrlSide Mods = C.GHOSTTY_MODS_CTRL_SIDE

	// ModAltSide indicates right Alt is pressed (0 = left, 1 = right).
	// Only meaningful when ModAlt is set.
	ModAltSide Mods = C.GHOSTTY_MODS_ALT_SIDE

	// ModSuperSide indicates right Super is pressed (0 = left, 1 = right).
	// Only meaningful when ModSuper is set.
	ModSuperSide Mods = C.GHOSTTY_MODS_SUPER_SIDE
)

// Key represents a physical key code. These are layout-independent and
// based on the W3C UI Events KeyboardEvent code standard.
//
// C: GhosttyKey
type Key int

// Writing System Keys (W3C § 3.1.1)
const (
	KeyUnidentified  Key = C.GHOSTTY_KEY_UNIDENTIFIED
	KeyBackquote     Key = C.GHOSTTY_KEY_BACKQUOTE
	KeyBackslash     Key = C.GHOSTTY_KEY_BACKSLASH
	KeyBracketLeft   Key = C.GHOSTTY_KEY_BRACKET_LEFT
	KeyBracketRight  Key = C.GHOSTTY_KEY_BRACKET_RIGHT
	KeyComma         Key = C.GHOSTTY_KEY_COMMA
	KeyDigit0        Key = C.GHOSTTY_KEY_DIGIT_0
	KeyDigit1        Key = C.GHOSTTY_KEY_DIGIT_1
	KeyDigit2        Key = C.GHOSTTY_KEY_DIGIT_2
	KeyDigit3        Key = C.GHOSTTY_KEY_DIGIT_3
	KeyDigit4        Key = C.GHOSTTY_KEY_DIGIT_4
	KeyDigit5        Key = C.GHOSTTY_KEY_DIGIT_5
	KeyDigit6        Key = C.GHOSTTY_KEY_DIGIT_6
	KeyDigit7        Key = C.GHOSTTY_KEY_DIGIT_7
	KeyDigit8        Key = C.GHOSTTY_KEY_DIGIT_8
	KeyDigit9        Key = C.GHOSTTY_KEY_DIGIT_9
	KeyEqual         Key = C.GHOSTTY_KEY_EQUAL
	KeyIntlBackslash Key = C.GHOSTTY_KEY_INTL_BACKSLASH
	KeyIntlRo        Key = C.GHOSTTY_KEY_INTL_RO
	KeyIntlYen       Key = C.GHOSTTY_KEY_INTL_YEN
	KeyA             Key = C.GHOSTTY_KEY_A
	KeyB             Key = C.GHOSTTY_KEY_B
	KeyC             Key = C.GHOSTTY_KEY_C
	KeyD             Key = C.GHOSTTY_KEY_D
	KeyE             Key = C.GHOSTTY_KEY_E
	KeyF             Key = C.GHOSTTY_KEY_F
	KeyG             Key = C.GHOSTTY_KEY_G
	KeyH             Key = C.GHOSTTY_KEY_H
	KeyI             Key = C.GHOSTTY_KEY_I
	KeyJ             Key = C.GHOSTTY_KEY_J
	KeyK             Key = C.GHOSTTY_KEY_K
	KeyL             Key = C.GHOSTTY_KEY_L
	KeyM             Key = C.GHOSTTY_KEY_M
	KeyN             Key = C.GHOSTTY_KEY_N
	KeyO             Key = C.GHOSTTY_KEY_O
	KeyP             Key = C.GHOSTTY_KEY_P
	KeyQ             Key = C.GHOSTTY_KEY_Q
	KeyR             Key = C.GHOSTTY_KEY_R
	KeyS             Key = C.GHOSTTY_KEY_S
	KeyT             Key = C.GHOSTTY_KEY_T
	KeyU             Key = C.GHOSTTY_KEY_U
	KeyV             Key = C.GHOSTTY_KEY_V
	KeyW             Key = C.GHOSTTY_KEY_W
	KeyX             Key = C.GHOSTTY_KEY_X
	KeyY             Key = C.GHOSTTY_KEY_Y
	KeyZ             Key = C.GHOSTTY_KEY_Z
	KeyMinus         Key = C.GHOSTTY_KEY_MINUS
	KeyPeriod        Key = C.GHOSTTY_KEY_PERIOD
	KeyQuote         Key = C.GHOSTTY_KEY_QUOTE
	KeySemicolon     Key = C.GHOSTTY_KEY_SEMICOLON
	KeySlash         Key = C.GHOSTTY_KEY_SLASH
)

// Functional Keys (W3C § 3.1.2)
const (
	KeyAltLeft      Key = C.GHOSTTY_KEY_ALT_LEFT
	KeyAltRight     Key = C.GHOSTTY_KEY_ALT_RIGHT
	KeyBackspace    Key = C.GHOSTTY_KEY_BACKSPACE
	KeyCapsLock     Key = C.GHOSTTY_KEY_CAPS_LOCK
	KeyContextMenu  Key = C.GHOSTTY_KEY_CONTEXT_MENU
	KeyControlLeft  Key = C.GHOSTTY_KEY_CONTROL_LEFT
	KeyControlRight Key = C.GHOSTTY_KEY_CONTROL_RIGHT
	KeyEnter        Key = C.GHOSTTY_KEY_ENTER
	KeyMetaLeft     Key = C.GHOSTTY_KEY_META_LEFT
	KeyMetaRight    Key = C.GHOSTTY_KEY_META_RIGHT
	KeyShiftLeft    Key = C.GHOSTTY_KEY_SHIFT_LEFT
	KeyShiftRight   Key = C.GHOSTTY_KEY_SHIFT_RIGHT
	KeySpace        Key = C.GHOSTTY_KEY_SPACE
	KeyTab          Key = C.GHOSTTY_KEY_TAB
	KeyConvert      Key = C.GHOSTTY_KEY_CONVERT
	KeyKanaMode     Key = C.GHOSTTY_KEY_KANA_MODE
	KeyNonConvert   Key = C.GHOSTTY_KEY_NON_CONVERT
)

// Control Pad Section (W3C § 3.2)
const (
	KeyDelete   Key = C.GHOSTTY_KEY_DELETE
	KeyEnd      Key = C.GHOSTTY_KEY_END
	KeyHelp     Key = C.GHOSTTY_KEY_HELP
	KeyHome     Key = C.GHOSTTY_KEY_HOME
	KeyInsert   Key = C.GHOSTTY_KEY_INSERT
	KeyPageDown Key = C.GHOSTTY_KEY_PAGE_DOWN
	KeyPageUp   Key = C.GHOSTTY_KEY_PAGE_UP
)

// Arrow Pad Section (W3C § 3.3)
const (
	KeyArrowDown  Key = C.GHOSTTY_KEY_ARROW_DOWN
	KeyArrowLeft  Key = C.GHOSTTY_KEY_ARROW_LEFT
	KeyArrowRight Key = C.GHOSTTY_KEY_ARROW_RIGHT
	KeyArrowUp    Key = C.GHOSTTY_KEY_ARROW_UP
)

// Numpad Section (W3C § 3.4)
const (
	KeyNumLock            Key = C.GHOSTTY_KEY_NUM_LOCK
	KeyNumpad0            Key = C.GHOSTTY_KEY_NUMPAD_0
	KeyNumpad1            Key = C.GHOSTTY_KEY_NUMPAD_1
	KeyNumpad2            Key = C.GHOSTTY_KEY_NUMPAD_2
	KeyNumpad3            Key = C.GHOSTTY_KEY_NUMPAD_3
	KeyNumpad4            Key = C.GHOSTTY_KEY_NUMPAD_4
	KeyNumpad5            Key = C.GHOSTTY_KEY_NUMPAD_5
	KeyNumpad6            Key = C.GHOSTTY_KEY_NUMPAD_6
	KeyNumpad7            Key = C.GHOSTTY_KEY_NUMPAD_7
	KeyNumpad8            Key = C.GHOSTTY_KEY_NUMPAD_8
	KeyNumpad9            Key = C.GHOSTTY_KEY_NUMPAD_9
	KeyNumpadAdd          Key = C.GHOSTTY_KEY_NUMPAD_ADD
	KeyNumpadBackspace    Key = C.GHOSTTY_KEY_NUMPAD_BACKSPACE
	KeyNumpadClear        Key = C.GHOSTTY_KEY_NUMPAD_CLEAR
	KeyNumpadClearEntry   Key = C.GHOSTTY_KEY_NUMPAD_CLEAR_ENTRY
	KeyNumpadComma        Key = C.GHOSTTY_KEY_NUMPAD_COMMA
	KeyNumpadDecimal      Key = C.GHOSTTY_KEY_NUMPAD_DECIMAL
	KeyNumpadDivide       Key = C.GHOSTTY_KEY_NUMPAD_DIVIDE
	KeyNumpadEnter        Key = C.GHOSTTY_KEY_NUMPAD_ENTER
	KeyNumpadEqual        Key = C.GHOSTTY_KEY_NUMPAD_EQUAL
	KeyNumpadMemoryAdd    Key = C.GHOSTTY_KEY_NUMPAD_MEMORY_ADD
	KeyNumpadMemoryClear  Key = C.GHOSTTY_KEY_NUMPAD_MEMORY_CLEAR
	KeyNumpadMemoryRecall Key = C.GHOSTTY_KEY_NUMPAD_MEMORY_RECALL
	KeyNumpadMemoryStore  Key = C.GHOSTTY_KEY_NUMPAD_MEMORY_STORE
	KeyNumpadMemorySub    Key = C.GHOSTTY_KEY_NUMPAD_MEMORY_SUBTRACT
	KeyNumpadMultiply     Key = C.GHOSTTY_KEY_NUMPAD_MULTIPLY
	KeyNumpadParenLeft    Key = C.GHOSTTY_KEY_NUMPAD_PAREN_LEFT
	KeyNumpadParenRight   Key = C.GHOSTTY_KEY_NUMPAD_PAREN_RIGHT
	KeyNumpadSubtract     Key = C.GHOSTTY_KEY_NUMPAD_SUBTRACT
	KeyNumpadSeparator    Key = C.GHOSTTY_KEY_NUMPAD_SEPARATOR
	KeyNumpadUp           Key = C.GHOSTTY_KEY_NUMPAD_UP
	KeyNumpadDown         Key = C.GHOSTTY_KEY_NUMPAD_DOWN
	KeyNumpadRight        Key = C.GHOSTTY_KEY_NUMPAD_RIGHT
	KeyNumpadLeft         Key = C.GHOSTTY_KEY_NUMPAD_LEFT
	KeyNumpadBegin        Key = C.GHOSTTY_KEY_NUMPAD_BEGIN
	KeyNumpadHome         Key = C.GHOSTTY_KEY_NUMPAD_HOME
	KeyNumpadEnd          Key = C.GHOSTTY_KEY_NUMPAD_END
	KeyNumpadInsert       Key = C.GHOSTTY_KEY_NUMPAD_INSERT
	KeyNumpadDelete       Key = C.GHOSTTY_KEY_NUMPAD_DELETE
	KeyNumpadPageUp       Key = C.GHOSTTY_KEY_NUMPAD_PAGE_UP
	KeyNumpadPageDown     Key = C.GHOSTTY_KEY_NUMPAD_PAGE_DOWN
)

// Function Section (W3C § 3.5)
const (
	KeyEscape      Key = C.GHOSTTY_KEY_ESCAPE
	KeyF1          Key = C.GHOSTTY_KEY_F1
	KeyF2          Key = C.GHOSTTY_KEY_F2
	KeyF3          Key = C.GHOSTTY_KEY_F3
	KeyF4          Key = C.GHOSTTY_KEY_F4
	KeyF5          Key = C.GHOSTTY_KEY_F5
	KeyF6          Key = C.GHOSTTY_KEY_F6
	KeyF7          Key = C.GHOSTTY_KEY_F7
	KeyF8          Key = C.GHOSTTY_KEY_F8
	KeyF9          Key = C.GHOSTTY_KEY_F9
	KeyF10         Key = C.GHOSTTY_KEY_F10
	KeyF11         Key = C.GHOSTTY_KEY_F11
	KeyF12         Key = C.GHOSTTY_KEY_F12
	KeyF13         Key = C.GHOSTTY_KEY_F13
	KeyF14         Key = C.GHOSTTY_KEY_F14
	KeyF15         Key = C.GHOSTTY_KEY_F15
	KeyF16         Key = C.GHOSTTY_KEY_F16
	KeyF17         Key = C.GHOSTTY_KEY_F17
	KeyF18         Key = C.GHOSTTY_KEY_F18
	KeyF19         Key = C.GHOSTTY_KEY_F19
	KeyF20         Key = C.GHOSTTY_KEY_F20
	KeyF21         Key = C.GHOSTTY_KEY_F21
	KeyF22         Key = C.GHOSTTY_KEY_F22
	KeyF23         Key = C.GHOSTTY_KEY_F23
	KeyF24         Key = C.GHOSTTY_KEY_F24
	KeyF25         Key = C.GHOSTTY_KEY_F25
	KeyFn          Key = C.GHOSTTY_KEY_FN
	KeyFnLock      Key = C.GHOSTTY_KEY_FN_LOCK
	KeyPrintScreen Key = C.GHOSTTY_KEY_PRINT_SCREEN
	KeyScrollLock  Key = C.GHOSTTY_KEY_SCROLL_LOCK
	KeyPause       Key = C.GHOSTTY_KEY_PAUSE
)

// Media Keys (W3C § 3.6)
const (
	KeyBrowserBack        Key = C.GHOSTTY_KEY_BROWSER_BACK
	KeyBrowserFavorites   Key = C.GHOSTTY_KEY_BROWSER_FAVORITES
	KeyBrowserForward     Key = C.GHOSTTY_KEY_BROWSER_FORWARD
	KeyBrowserHome        Key = C.GHOSTTY_KEY_BROWSER_HOME
	KeyBrowserRefresh     Key = C.GHOSTTY_KEY_BROWSER_REFRESH
	KeyBrowserSearch      Key = C.GHOSTTY_KEY_BROWSER_SEARCH
	KeyBrowserStop        Key = C.GHOSTTY_KEY_BROWSER_STOP
	KeyEject              Key = C.GHOSTTY_KEY_EJECT
	KeyLaunchApp1         Key = C.GHOSTTY_KEY_LAUNCH_APP_1
	KeyLaunchApp2         Key = C.GHOSTTY_KEY_LAUNCH_APP_2
	KeyLaunchMail         Key = C.GHOSTTY_KEY_LAUNCH_MAIL
	KeyMediaPlayPause     Key = C.GHOSTTY_KEY_MEDIA_PLAY_PAUSE
	KeyMediaSelect        Key = C.GHOSTTY_KEY_MEDIA_SELECT
	KeyMediaStop          Key = C.GHOSTTY_KEY_MEDIA_STOP
	KeyMediaTrackNext     Key = C.GHOSTTY_KEY_MEDIA_TRACK_NEXT
	KeyMediaTrackPrevious Key = C.GHOSTTY_KEY_MEDIA_TRACK_PREVIOUS
	KeyPower              Key = C.GHOSTTY_KEY_POWER
	KeySleep              Key = C.GHOSTTY_KEY_SLEEP
	KeyAudioVolumeDown    Key = C.GHOSTTY_KEY_AUDIO_VOLUME_DOWN
	KeyAudioVolumeMute    Key = C.GHOSTTY_KEY_AUDIO_VOLUME_MUTE
	KeyAudioVolumeUp      Key = C.GHOSTTY_KEY_AUDIO_VOLUME_UP
	KeyWakeUp             Key = C.GHOSTTY_KEY_WAKE_UP
)

// Legacy, Non-standard, and Special Keys (W3C § 3.7)
const (
	KeyCopy  Key = C.GHOSTTY_KEY_COPY
	KeyCut   Key = C.GHOSTTY_KEY_CUT
	KeyPaste Key = C.GHOSTTY_KEY_PASTE
)

// NewKeyEvent creates a new key event with default values. The event
// must be freed with Close when no longer needed.
func NewKeyEvent() (*KeyEvent, error) {
	var ptr C.GhosttyKeyEvent
	if err := resultError(C.ghostty_key_event_new(nil, &ptr)); err != nil {
		return nil, err
	}
	return &KeyEvent{ptr: ptr}, nil
}

// Close frees the underlying key event handle. After this call, the
// key event must not be used, except that calling Close again is a safe
// no-op.
func (e *KeyEvent) Close() {
	if e == nil || e.ptr == nil {
		return
	}
	C.ghostty_key_event_free(e.ptr)
	e.ptr = nil
	e.freeUTF8()
}

// freeUTF8 releases the event's copy of its text, if it has one.
func (e *KeyEvent) freeUTF8() {
	if e.utf8 != nil {
		Free(e.utf8, e.utf8Len)
	}
	e.utf8 = nil
	e.utf8Len = 0
}

// SetAction sets the key action (press, release, repeat).
func (e *KeyEvent) SetAction(action KeyAction) error {
	return resultError(C.ghostty_key_event_set_action(e.ptr, C.GhosttyKeyAction(action)))
}

// Action returns the key action (press, release, repeat).
func (e *KeyEvent) Action() KeyAction {
	return KeyAction(C.ghostty_key_event_get_action(e.ptr))
}

// SetKey sets the physical key code.
func (e *KeyEvent) SetKey(key Key) error {
	return resultError(C.ghostty_key_event_set_key(e.ptr, C.GhosttyKey(key)))
}

// Key returns the physical key code.
func (e *KeyEvent) Key() Key {
	return Key(C.ghostty_key_event_get_key(e.ptr))
}

// SetMods sets the modifier keys bitmask.
func (e *KeyEvent) SetMods(mods Mods) error {
	return resultError(C.ghostty_key_event_set_mods(e.ptr, C.GhosttyMods(mods)))
}

// Mods returns the modifier keys bitmask.
func (e *KeyEvent) Mods() Mods {
	return Mods(C.ghostty_key_event_get_mods(e.ptr))
}

// SetConsumedMods sets the consumed modifiers bitmask.
func (e *KeyEvent) SetConsumedMods(mods Mods) error {
	return resultError(C.ghostty_key_event_set_consumed_mods(e.ptr, C.GhosttyMods(mods)))
}

// ConsumedMods returns the consumed modifiers bitmask.
func (e *KeyEvent) ConsumedMods() Mods {
	return Mods(C.ghostty_key_event_get_consumed_mods(e.ptr))
}

// SetComposing sets whether the key event is part of a composition sequence.
func (e *KeyEvent) SetComposing(composing bool) error {
	return resultError(C.ghostty_key_event_set_composing(e.ptr, C.bool(composing)))
}

// Composing reports whether the key event is part of a composition sequence.
func (e *KeyEvent) Composing() bool {
	return bool(C.ghostty_key_event_get_composing(e.ptr))
}

// SetUTF8 sets the UTF-8 text generated by the key for the current
// keyboard layout. Must contain the unmodified character before any
// Ctrl/Meta transformations. Do not pass C0 control characters or
// platform function key codes; pass an empty string instead and let
// the encoder use the logical key.
//
// The event keeps its own copy of the text, so s does not need to outlive
// this call.
func (e *KeyEvent) SetUTF8(s string) error {
	// An empty string clears the text. Its length is zero, so libghostty never
	// reads the pointer and there is nothing to copy.
	length := uintptr(len(s))
	var ptr unsafe.Pointer
	if length > 0 {
		ptr = Alloc(length)
		if ptr == nil {
			return &Error{Result: ResultOutOfMemory}
		}
		copy(unsafe.Slice((*byte)(ptr), len(s)), s)
	}

	if err := resultError(C.ghostty_key_event_set_utf8(e.ptr, C.GhosttyString{
		ptr: (*C.uint8_t)(ptr),
		len: C.size_t(length),
	})); err != nil {
		// The event still points at its previous text, so keep that copy.
		if ptr != nil {
			Free(ptr, length)
		}
		return err
	}

	e.freeUTF8()
	e.utf8 = ptr
	e.utf8Len = length
	return nil
}

// UTF8 returns the UTF-8 text generated by the key event.
func (e *KeyEvent) UTF8() string {
	s := C.ghostty_key_event_get_utf8(e.ptr)
	if s.len == 0 {
		return ""
	}
	return C.GoStringN((*C.char)(unsafe.Pointer(s.ptr)), C.int(s.len))
}

// SetUnshiftedCodepoint sets the unshifted Unicode codepoint.
func (e *KeyEvent) SetUnshiftedCodepoint(cp rune) error {
	return resultError(C.ghostty_key_event_set_unshifted_codepoint(e.ptr, C.uint32_t(cp)))
}

// UnshiftedCodepoint returns the unshifted Unicode codepoint.
func (e *KeyEvent) UnshiftedCodepoint() rune {
	return rune(C.ghostty_key_event_get_unshifted_codepoint(e.ptr))
}

// KeyEventWin32 holds the values that Windows reports for a key. Set it
// on a key event with [KeyEvent.SetWin32].
//
// Only the Windows key record encoding ([KeyEncoderOptWin32Input]) uses
// these values. A key record contains a virtual key code, a scan code and
// a character, and all three depend on the keyboard layout. A [KeyEvent]
// does not describe the layout, so the encoder normally derives these
// values. The derived values are right for most keys, but not for every
// key on layouts such as German, Spanish, Nordic and Japanese. A program
// that reads keys from Windows messages already has the real values and
// can pass them here.
//
// Every field is optional. A field left at its zero value is derived by
// the encoder, so the zero KeyEventWin32 has the same effect as never
// setting one.
//
// The values come from the key's message (WM_KEYDOWN, WM_KEYUP,
// WM_SYSKEYDOWN or WM_SYSKEYUP) and from the WM_CHAR or WM_SYSCHAR
// messages that TranslateMessage posts after it. For a key press:
//
//	w := libghostty.KeyEventWin32{
//		VirtualKey: uint8(keyMsg.WParam),
//		ScanCode:   uint8(keyMsg.LParam >> 16),
//		Extended:   keyMsg.LParam&(1<<24) != 0,
//		HasChar:    true,
//	}
//	if len(charMsgs) > 0 {
//		w.Char = uint16(charMsgs[0].WParam)
//	}
//	if err := ev.SetWin32(w); err != nil {
//		return err
//	}
//
// C: GhosttyKeyEventWin32. The C struct stores each code in 16 bits but
// accepts only values up to 0xFF, so this type uses uint8 for the codes.
type KeyEventWin32 struct {
	// VirtualKey is the virtual key code, from the wParam of the key's
	// message. Zero means the encoder derives it.
	//
	// Pass the code exactly as Windows reports it. Windows has already
	// applied Num Lock and Ctrl to it. For example, the keypad 8 key with
	// Num Lock off is VK_UP (0x26), and Ctrl+Pause is VK_CANCEL (0x03).
	//
	// Setting a code also affects keys the encoder couldn't otherwise
	// encode. A key event whose key is [KeyUnidentified] gets a key
	// record with this code. If the code is VK_PROCESSKEY (0xE5), which
	// Windows uses for a key that an input method handled, the event's
	// text is sent as plain text instead of a key record.
	VirtualKey uint8

	// ScanCode is the scan code, from bits 16 to 23 of the key's lParam.
	// Zero means the encoder derives it.
	//
	// Some Windows functions, such as MapVirtualKey with
	// MAPVK_VK_TO_VSC_EX, return the scan code of an extended key with a
	// 0xE0 prefix, such as 0xE01D for right Ctrl. Pass only the low byte
	// (0x1D) and set Extended.
	ScanCode uint8

	// Extended reports whether the key is an extended key, from bit 24 of
	// the key's lParam. Extended keys include right Ctrl, right Alt, the
	// arrow keys and the keypad's Enter key.
	//
	// Extended is used only when ScanCode is set. When the encoder
	// derives the scan code, it also derives this flag.
	Extended bool

	// HasChar reports whether Char is set. If HasChar is false, the
	// encoder derives the character from the key event's text, key and
	// modifiers, and from VirtualKey if it is set.
	//
	// Char needs this separate flag because zero is a meaningful value
	// for it. Some keys type nothing, such as Ctrl with certain keys on
	// some layouts. A program that reads the character messages knows the
	// answer either way, so it should set HasChar for every key, and leave
	// Char at zero when no character message arrived.
	HasChar bool

	// Char is the character the key typed, as one UTF-16 code unit. It is
	// the wParam of the first WM_CHAR or WM_SYSCHAR message after the
	// key's message. Zero means the key typed nothing. Char is used only
	// when HasChar is true. Windows calls this field UnicodeChar.
	//
	// Some characters, including most emoji, need two UTF-16 code units,
	// and Windows posts one message for each. For these, set Char to
	// either unit and pass the whole character to [KeyEvent.SetUTF8]. The
	// encoder then sends one key record for each unit, as Windows does.
	//
	// Windows repeats a key's character when the key is released. Set the
	// same Char on the release as on the press. If a release has no
	// character, the encoder derives one.
	Char uint16
}

// SetWin32 sets the values that Windows reported for the key. See
// [KeyEventWin32] for what each value means and where it comes from.
// Only the Windows key record encoding ([KeyEncoderOptWin32Input]) uses
// them, so they are safe to set for every key.
//
// Like every other field of a key event, the values remain until they
// are set again. A program that reuses one event for many keys should
// call SetWin32 for every key, passing the zero value when it has no
// Windows data for that key:
//
//	ev.SetWin32(libghostty.KeyEventWin32{})
//
// Otherwise, values from one key are used for the next.
//
// SetWin32 returns an error if the event has been closed. It does not
// allocate.
func (e *KeyEvent) SetWin32(w KeyEventWin32) error {
	// The struct is passed by value and contains no pointers, so cgo has
	// nothing to move to the heap. Its codes are uint8, so they never
	// exceed the 0xFF that libghostty accepts.
	return resultError(C.ghostty_key_event_set_win32(e.ptr, C.GhosttyKeyEventWin32{
		virtual_key:      C.uint16_t(w.VirtualKey),
		scan_code:        C.uint16_t(w.ScanCode),
		extended:         C.bool(w.Extended),
		has_unicode_char: C.bool(w.HasChar),
		unicode_char:     C.uint16_t(w.Char),
	}))
}

// Win32 returns the values last set with [KeyEvent.SetWin32]. It returns
// the zero value if no values were set. It does not allocate.
func (e *KeyEvent) Win32() KeyEventWin32 {
	w := C.ghostty_key_event_get_win32(e.ptr)

	// libghostty stores only what SetWin32 passed, so each code fits in a
	// uint8.
	return KeyEventWin32{
		VirtualKey: uint8(w.virtual_key),
		ScanCode:   uint8(w.scan_code),
		Extended:   bool(w.extended),
		HasChar:    bool(w.has_unicode_char),
		Char:       uint16(w.unicode_char),
	}
}
