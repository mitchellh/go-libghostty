package libghostty

// Terminal data getters wrapping ghostty_terminal_get().
// Functions are ordered alphabetically.

/*
#include <ghostty/vt.h>

// Calls that do not allocate
//
// When Go passes a pointer to a C function, the Go compiler must assume
// that C might keep the pointer. To be safe, it moves the value the
// pointer refers to from the stack to the heap. A getter that passes the
// address of a local variable to C therefore allocates on every call.
//
// Two cgo directives remove that cost. "#cgo noescape f" promises that f
// does not keep any pointer it is given. "#cgo nocallback f" promises
// that f never calls back into Go. The compiler keeps the value on the
// stack only when a function has both. Either one alone has no effect on
// allocation.
//
// A broken promise is serious. If a noescape function keeps a pointer,
// memory is corrupted and nothing reports it. If a nocallback function
// calls Go, the Go runtime stops the program.
//
// So in this package a C function gets both directives only after its
// libghostty source, and everything that source calls, has been read and
// found to do all of the following on every path:
//
//   - It does not keep any pointer it was given after it returns.
//   - It does not call into Go. libghostty calls Go for terminal effects
//     (anything that processes VT input), for the io reader and writer,
//     and for the functions set with the Sys* setters. That includes the
//     log function from SysSetLog, so the code must not log at all.
//   - It does not allocate memory. libghostty logs some allocation
//     failures, and logging can call Go.
//
// When in doubt, leave a function without the directives. Check the
// functions again whenever the pinned libghostty version changes them.
// TestNoCallbackWithLog fails if one of them starts to log.
//
// A function that receives no pointer to Go memory, only handles and
// plain values, does not allocate either way. It gets no directives,
// even when it would qualify.
//
// The functions with directives are terminal_get_noescape, below, and
// ghostty_key_encoder_set and ghostty_key_encoder_encode in
// key_encoder.go.

// terminal_get_noescape calls ghostty_terminal_get. It exists so that the
// directives apply only to the getters that call it by this name.
//
// The directives apply to a whole C function, but what
// ghostty_terminal_get does depends on the data it is asked for. Call
// this function only for data whose code in libghostty (getTyped in
// src/terminal/c/terminal.zig) has been read and only copies or converts
// terminal fields. Use ghostty_terminal_get for anything else, including
// any data added in a later libghostty version.
//
// These still use ghostty_terminal_get, because their code goes deeper
// into the terminal and has not been checked: SCROLLBAR, SELECTION,
// MEMORY_USAGE, and KITTY_GRAPHICS (in terminal.go).
static inline GhosttyResult terminal_get_noescape(
	GhosttyTerminal terminal,
	GhosttyTerminalData data,
	void *out) {
	return ghostty_terminal_get(terminal, data, out);
}

#cgo noescape terminal_get_noescape
#cgo nocallback terminal_get_noescape

// Helper to create a properly initialized GhosttyTerminalMemoryUsage (sized struct).
static inline GhosttyTerminalMemoryUsage init_terminal_memory_usage() {
	GhosttyTerminalMemoryUsage u = GHOSTTY_INIT_SIZED(GhosttyTerminalMemoryUsage);
	return u;
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// TerminalData identifies a data field for terminal queries.
// C: GhosttyTerminalData
type TerminalData int

const (
	// TerminalDataInvalid is an invalid / sentinel value.
	TerminalDataInvalid TerminalData = C.GHOSTTY_TERMINAL_DATA_INVALID

	// TerminalDataCols is the terminal width in cells (uint16_t).
	TerminalDataCols TerminalData = C.GHOSTTY_TERMINAL_DATA_COLS

	// TerminalDataRows is the terminal height in cells (uint16_t).
	TerminalDataRows TerminalData = C.GHOSTTY_TERMINAL_DATA_ROWS

	// TerminalDataCursorX is the cursor column position, 0-indexed (uint16_t).
	TerminalDataCursorX TerminalData = C.GHOSTTY_TERMINAL_DATA_CURSOR_X

	// TerminalDataCursorY is the cursor row position within the active area,
	// 0-indexed (uint16_t).
	TerminalDataCursorY TerminalData = C.GHOSTTY_TERMINAL_DATA_CURSOR_Y

	// TerminalDataCursorPendingWrap indicates whether the cursor has a
	// pending wrap (bool).
	TerminalDataCursorPendingWrap TerminalData = C.GHOSTTY_TERMINAL_DATA_CURSOR_PENDING_WRAP

	// TerminalDataActiveScreen is the currently active screen
	// (GhosttyTerminalScreen).
	TerminalDataActiveScreen TerminalData = C.GHOSTTY_TERMINAL_DATA_ACTIVE_SCREEN

	// TerminalDataCursorVisible indicates whether the cursor is visible,
	// DEC mode 25 (bool).
	TerminalDataCursorVisible TerminalData = C.GHOSTTY_TERMINAL_DATA_CURSOR_VISIBLE

	// TerminalDataKittyKeyboardFlags is the current Kitty keyboard protocol
	// flags (uint8_t).
	TerminalDataKittyKeyboardFlags TerminalData = C.GHOSTTY_TERMINAL_DATA_KITTY_KEYBOARD_FLAGS

	// TerminalDataScrollbar is the scrollbar state for the terminal viewport
	// (GhosttyTerminalScrollbar).
	TerminalDataScrollbar TerminalData = C.GHOSTTY_TERMINAL_DATA_SCROLLBAR

	// TerminalDataCursorSGRStyle is the current SGR style of the cursor
	// (GhosttyStyle).
	TerminalDataCursorSGRStyle TerminalData = C.GHOSTTY_TERMINAL_DATA_CURSOR_SGR_STYLE

	// TerminalDataMouseTracking indicates whether any mouse tracking mode
	// is active (bool).
	TerminalDataMouseTracking TerminalData = C.GHOSTTY_TERMINAL_DATA_MOUSE_TRACKING

	// TerminalDataTitle is the terminal title as set by escape sequences
	// (GhosttyString).
	TerminalDataTitle TerminalData = C.GHOSTTY_TERMINAL_DATA_TITLE

	// TerminalDataPwd is the terminal's current working directory as set
	// by escape sequences (GhosttyString).
	TerminalDataPwd TerminalData = C.GHOSTTY_TERMINAL_DATA_PWD

	// TerminalDataTotalRows is the total number of rows in the active screen
	// including scrollback (size_t).
	TerminalDataTotalRows TerminalData = C.GHOSTTY_TERMINAL_DATA_TOTAL_ROWS

	// TerminalDataScrollbackRows is the number of scrollback rows (size_t).
	TerminalDataScrollbackRows TerminalData = C.GHOSTTY_TERMINAL_DATA_SCROLLBACK_ROWS

	// TerminalDataWidthPx is the total terminal width in pixels (uint32_t).
	TerminalDataWidthPx TerminalData = C.GHOSTTY_TERMINAL_DATA_WIDTH_PX

	// TerminalDataHeightPx is the total terminal height in pixels (uint32_t).
	TerminalDataHeightPx TerminalData = C.GHOSTTY_TERMINAL_DATA_HEIGHT_PX

	// TerminalDataColorForeground is the effective foreground color
	// (GhosttyColorRgb).
	TerminalDataColorForeground TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_FOREGROUND

	// TerminalDataColorBackground is the effective background color
	// (GhosttyColorRgb).
	TerminalDataColorBackground TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_BACKGROUND

	// TerminalDataColorCursor is the effective cursor color
	// (GhosttyColorRgb).
	TerminalDataColorCursor TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_CURSOR

	// TerminalDataColorPalette is the current 256-color palette
	// (GhosttyColorRgb[256]).
	TerminalDataColorPalette TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_PALETTE

	// TerminalDataColorForegroundDefault is the default foreground color,
	// ignoring OSC overrides (GhosttyColorRgb).
	TerminalDataColorForegroundDefault TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_FOREGROUND_DEFAULT

	// TerminalDataColorBackgroundDefault is the default background color,
	// ignoring OSC overrides (GhosttyColorRgb).
	TerminalDataColorBackgroundDefault TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_BACKGROUND_DEFAULT

	// TerminalDataColorCursorDefault is the default cursor color,
	// ignoring OSC overrides (GhosttyColorRgb).
	TerminalDataColorCursorDefault TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_CURSOR_DEFAULT

	// TerminalDataColorPaletteDefault is the default 256-color palette,
	// ignoring OSC overrides (GhosttyColorRgb[256]).
	TerminalDataColorPaletteDefault TerminalData = C.GHOSTTY_TERMINAL_DATA_COLOR_PALETTE_DEFAULT

	// TerminalDataKittyImageStorageLimit is the Kitty image storage limit
	// in bytes for the active screen (uint64_t).
	TerminalDataKittyImageStorageLimit TerminalData = C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_STORAGE_LIMIT

	// TerminalDataKittyImageMediumFile indicates whether the file medium
	// is enabled for Kitty image loading (bool).
	TerminalDataKittyImageMediumFile TerminalData = C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_MEDIUM_FILE

	// TerminalDataKittyImageMediumTempFile is the directory allowed for
	// temporary-file image loading, or an empty string when disabled
	// (GhosttyString).
	TerminalDataKittyImageMediumTempFile TerminalData = C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_MEDIUM_TEMP_FILE

	// TerminalDataKittyImageMediumSharedMem indicates whether the shared
	// memory medium is enabled for Kitty image loading (bool).
	TerminalDataKittyImageMediumSharedMem TerminalData = C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_MEDIUM_SHARED_MEM

	// TerminalDataKittyGraphics is the Kitty graphics image storage for
	// the active screen (GhosttyKittyGraphics).
	TerminalDataKittyGraphics TerminalData = C.GHOSTTY_TERMINAL_DATA_KITTY_GRAPHICS

	// TerminalDataSelection is the active screen's current selection
	// (GhosttySelection).
	TerminalDataSelection TerminalData = C.GHOSTTY_TERMINAL_DATA_SELECTION

	// TerminalDataViewportActive indicates whether the viewport is pinned
	// to the active terminal area rather than scrolled into history (bool).
	TerminalDataViewportActive TerminalData = C.GHOSTTY_TERMINAL_DATA_VIEWPORT_ACTIVE

	// TerminalDataVTProcessingError indicates whether VT processing ever
	// encountered a non-gracefully handled semantic update failure (bool).
	TerminalDataVTProcessingError TerminalData = C.GHOSTTY_TERMINAL_DATA_VT_PROCESSING_ERROR

	// TerminalDataScrollbackMaxBytes is the configured approximate byte
	// limit (size_t), or GHOSTTY_NO_VALUE when unlimited.
	TerminalDataScrollbackMaxBytes TerminalData = C.GHOSTTY_TERMINAL_DATA_SCROLLBACK_MAX_BYTES

	// TerminalDataScrollbackMaxLines is the configured approximate physical
	// line limit (size_t), or GHOSTTY_NO_VALUE when unlimited.
	TerminalDataScrollbackMaxLines TerminalData = C.GHOSTTY_TERMINAL_DATA_SCROLLBACK_MAX_LINES

	// TerminalDataContinuationMaxBytes is the configured maximum retained VT
	// continuation size in bytes (size_t). Zero means tracking is disabled.
	TerminalDataContinuationMaxBytes TerminalData = C.GHOSTTY_TERMINAL_DATA_CONTINUATION_MAX_BYTES

	// TerminalDataMode gets the current value of a terminal mode. The caller
	// initializes the mode field of a GhosttyTerminalModeConfig and the query
	// writes its value field (GhosttyTerminalModeConfig).
	TerminalDataMode TerminalData = C.GHOSTTY_TERMINAL_DATA_MODE

	// TerminalDataVTGround indicates whether VT processing is between UTF-8
	// codepoints and terminal sequences (bool).
	TerminalDataVTGround TerminalData = C.GHOSTTY_TERMINAL_DATA_VT_GROUND

	// TerminalDataCursorAtPrompt indicates whether the cursor is currently at
	// a semantic shell prompt or input area (bool).
	TerminalDataCursorAtPrompt TerminalData = C.GHOSTTY_TERMINAL_DATA_CURSOR_AT_PROMPT

	// TerminalDataKittyClipboardWriteMaxBytes is the configured maximum number
	// of decoded bytes in a single Kitty clipboard protocol write (size_t).
	TerminalDataKittyClipboardWriteMaxBytes TerminalData = C.GHOSTTY_TERMINAL_DATA_CLIPBOARD_WRITE_MAX_BYTES

	// TerminalDataMouseShape is the mouse pointer shape requested through
	// OSC 22 (GhosttyMouseShape). See [Terminal.MouseShape].
	TerminalDataMouseShape TerminalData = C.GHOSTTY_TERMINAL_DATA_MOUSE_SHAPE

	// TerminalDataMemoryUsage is the memory held by the terminal
	// (GhosttyTerminalMemoryUsage). See [Terminal.MemoryUsage].
	TerminalDataMemoryUsage TerminalData = C.GHOSTTY_TERMINAL_DATA_MEMORY_USAGE

	// TerminalDataMouseShiftCapture indicates whether the program wants
	// mouse events with shift held, as set by XTSHIFTESCAPE (bool).
	// Reading it returns [ResultNoValue] until the program sets it.
	// See [Terminal.MouseShiftCapture].
	TerminalDataMouseShiftCapture TerminalData = C.GHOSTTY_TERMINAL_DATA_MOUSE_SHIFT_CAPTURE

	// TerminalDataModifyOtherKeysState2 indicates whether the program has
	// turned on xterm's modifyOtherKeys state 2 (bool).
	// See [Terminal.ModifyOtherKeysState2].
	TerminalDataModifyOtherKeysState2 TerminalData = C.GHOSTTY_TERMINAL_DATA_MODIFY_OTHER_KEYS_STATE_2
)

// ActiveScreen returns which screen buffer is currently active.
func (t *Terminal) ActiveScreen() (TerminalScreen, error) {
	var v C.GhosttyTerminalScreen
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_ACTIVE_SCREEN, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return TerminalScreen(v), nil
}

// Cols returns the terminal width in cells.
func (t *Terminal) Cols() (uint16, error) {
	var v C.uint16_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_COLS, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return uint16(v), nil
}

// ColorBackground returns the effective background color (OSC override
// or default). Returns nil if no background color is set.
func (t *Terminal) ColorBackground() (*ColorRGB, error) {
	return t.getColorRGB(C.GHOSTTY_TERMINAL_DATA_COLOR_BACKGROUND)
}

// ColorBackgroundDefault returns the default background color, ignoring
// any OSC override. Returns nil if no default is set.
func (t *Terminal) ColorBackgroundDefault() (*ColorRGB, error) {
	return t.getColorRGB(C.GHOSTTY_TERMINAL_DATA_COLOR_BACKGROUND_DEFAULT)
}

// ColorCursor returns the effective cursor color (OSC override or
// default). Returns nil if no cursor color is set.
func (t *Terminal) ColorCursor() (*ColorRGB, error) {
	return t.getColorRGB(C.GHOSTTY_TERMINAL_DATA_COLOR_CURSOR)
}

// ColorCursorDefault returns the default cursor color, ignoring any
// OSC override. Returns nil if no default is set.
func (t *Terminal) ColorCursorDefault() (*ColorRGB, error) {
	return t.getColorRGB(C.GHOSTTY_TERMINAL_DATA_COLOR_CURSOR_DEFAULT)
}

// ColorForeground returns the effective foreground color (OSC override
// or default). Returns nil if no foreground color is set.
func (t *Terminal) ColorForeground() (*ColorRGB, error) {
	return t.getColorRGB(C.GHOSTTY_TERMINAL_DATA_COLOR_FOREGROUND)
}

// ColorForegroundDefault returns the default foreground color, ignoring
// any OSC override. Returns nil if no default is set.
func (t *Terminal) ColorForegroundDefault() (*ColorRGB, error) {
	return t.getColorRGB(C.GHOSTTY_TERMINAL_DATA_COLOR_FOREGROUND_DEFAULT)
}

// ColorPalette returns the current 256-color palette (with any OSC
// overrides applied).
func (t *Terminal) ColorPalette() (*Palette, error) {
	return t.getPalette(C.GHOSTTY_TERMINAL_DATA_COLOR_PALETTE)
}

// ColorPaletteDefault returns the default 256-color palette, ignoring
// any OSC overrides.
func (t *Terminal) ColorPaletteDefault() (*Palette, error) {
	return t.getPalette(C.GHOSTTY_TERMINAL_DATA_COLOR_PALETTE_DEFAULT)
}

// GetMulti queries multiple terminal data fields in a single cgo call.
// This is a low-level function. Prefer the typed getters (Cols, Rows,
// CursorX, etc.) for normal use. GetMulti is useful when you need many
// fields at once and want to avoid per-field cgo overhead.
//
// Each element in keys specifies a data kind, and the corresponding
// element in values must be an unsafe.Pointer to a variable whose type
// matches the "Output type" documented for that key in the upstream C
// header (ghostty/vt/terminal.h, GhosttyTerminalData enum).
// Use a Go type with the same size as the C type, such as uint32
// for uint32_t, bool for bool, and int32 for an enum.
//
// GetMulti returns an error if keys and values have different lengths
// or if a key cannot be read. In the second case, values for the keys
// before it may already have been written.
//
// Example:
//
//	var cols, rows uint16
//	err := t.GetMulti(
//		[]TerminalData{TerminalDataCols, TerminalDataRows},
//		[]unsafe.Pointer{unsafe.Pointer(&cols), unsafe.Pointer(&rows)},
//	)
//
// C: ghostty_terminal_get_multi
func (t *Terminal) GetMulti(keys []TerminalData, values []unsafe.Pointer) error {
	if len(keys) != len(values) {
		return errors.New("libghostty: keys and values must have the same length")
	}
	if len(keys) == 0 {
		return nil
	}
	// Copy the keys and output pointers into C memory. See get_multi.go.
	var args getMultiArgs
	cKeys, err := allocWithKeys[C.GhosttyTerminalData](&args, keys, values)
	if err != nil {
		return err
	}
	defer args.free()
	return resultError(C.ghostty_terminal_get_multi(
		t.ptr,
		C.size_t(len(keys)),
		cKeys,
		args.values,
		nil,
	))
}

// CursorAtPrompt reports whether the cursor is currently at a semantic shell
// prompt or input area. It returns false when semantic prompt information is
// unavailable or the alternate screen is active.
func (t *Terminal) CursorAtPrompt() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_CURSOR_AT_PROMPT,
		unsafe.Pointer(&v),
	)); err != nil {
		return false, err
	}
	return bool(v), nil
}

// CursorPendingWrap reports whether the cursor has a pending wrap
// (the next printed character will soft-wrap to the next line).
func (t *Terminal) CursorPendingWrap() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_CURSOR_PENDING_WRAP, unsafe.Pointer(&v))); err != nil {
		return false, err
	}
	return bool(v), nil
}

// CursorSGRStyle returns the current SGR style of the cursor. This is
// the style that will be applied to newly printed characters. It is not
// the cursor shape, which is a [CursorStyle].
func (t *Terminal) CursorSGRStyle() (*Style, error) {
	var cs C.GhosttyStyle
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_CURSOR_SGR_STYLE, unsafe.Pointer(&cs))); err != nil {
		return nil, err
	}
	return &Style{c: cs}, nil
}

// CursorVisible reports whether the cursor is visible (DEC mode 25).
func (t *Terminal) CursorVisible() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_CURSOR_VISIBLE, unsafe.Pointer(&v))); err != nil {
		return false, err
	}
	return bool(v), nil
}

// CursorX returns the cursor column position (0-indexed).
func (t *Terminal) CursorX() (uint16, error) {
	var v C.uint16_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_CURSOR_X, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return uint16(v), nil
}

// CursorY returns the cursor row position within the active area
// (0-indexed).
func (t *Terminal) CursorY() (uint16, error) {
	var v C.uint16_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_CURSOR_Y, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return uint16(v), nil
}

// ContinuationMaxBytes returns the configured maximum retained VT
// continuation size. Zero means continuation tracking is disabled.
func (t *Terminal) ContinuationMaxBytes() (uint, error) {
	var v C.size_t
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_CONTINUATION_MAX_BYTES,
		unsafe.Pointer(&v),
	)); err != nil {
		return 0, err
	}
	return uint(v), nil
}

// HeightPx returns the total terminal height in pixels
// (rows * cell_height_px as set by Resize).
func (t *Terminal) HeightPx() (uint32, error) {
	var v C.uint32_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_HEIGHT_PX, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return uint32(v), nil
}

// KittyClipboardWriteMaxBytes returns the maximum number of decoded bytes in a
// single Kitty clipboard protocol write. The limit applies to OSC 5522 and not
// OSC 52.
func (t *Terminal) KittyClipboardWriteMaxBytes() (uint, error) {
	var limit C.size_t
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_CLIPBOARD_WRITE_MAX_BYTES,
		unsafe.Pointer(&limit),
	)); err != nil {
		return 0, err
	}
	return uint(limit), nil
}

// KittyKeyboardFlags returns the current Kitty keyboard protocol flags.
// It does not allocate, so it is cheap enough to call for every key.
func (t *Terminal) KittyKeyboardFlags() (KittyKeyFlags, error) {
	var v C.uint8_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_KITTY_KEYBOARD_FLAGS, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return KittyKeyFlags(v), nil
}

// KittyImageMediumFile reports whether Kitty image loading via arbitrary
// files is enabled for the active screen.
func (t *Terminal) KittyImageMediumFile() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_MEDIUM_FILE,
		unsafe.Pointer(&v),
	)); err != nil {
		return false, err
	}
	return bool(v), nil
}

// KittyImageMediumSharedMem reports whether Kitty image loading via shared
// memory is enabled for the active screen.
func (t *Terminal) KittyImageMediumSharedMem() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_MEDIUM_SHARED_MEM,
		unsafe.Pointer(&v),
	)); err != nil {
		return false, err
	}
	return bool(v), nil
}

// KittyImageMediumTempFile returns the directory allowed for Kitty
// temporary-file image loading. An empty string means the medium is disabled.
func (t *Terminal) KittyImageMediumTempFile() (string, error) {
	var s C.GhosttyString
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_MEDIUM_TEMP_FILE,
		unsafe.Pointer(&s),
	)); err != nil {
		return "", err
	}
	return C.GoStringN((*C.char)(unsafe.Pointer(s.ptr)), C.int(s.len)), nil
}

// KittyImageStorageLimit returns the active screen's Kitty image storage
// limit in bytes. Zero means the protocol is disabled.
func (t *Terminal) KittyImageStorageLimit() (uint64, error) {
	var v C.uint64_t
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_KITTY_IMAGE_STORAGE_LIMIT,
		unsafe.Pointer(&v),
	)); err != nil {
		return 0, err
	}
	return uint64(v), nil
}

// MemoryUsage reports how much memory the terminal holds. See
// [MemoryUsage] for what each figure means.
//
// MemoryUsage never decompresses scrollback, but it does visit every page,
// so its cost grows with the amount of scrollback. Call it periodically,
// for example on a timer, rather than after every write.
func (t *Terminal) MemoryUsage() (MemoryUsage, error) {
	v := C.init_terminal_memory_usage()
	if err := resultError(C.ghostty_terminal_get(t.ptr, C.GHOSTTY_TERMINAL_DATA_MEMORY_USAGE, unsafe.Pointer(&v))); err != nil {
		return MemoryUsage{}, err
	}
	return MemoryUsage{
		CompressionSupported: bool(v.compression_supported),
		Primary: ScreenMemoryUsage{
			Pages:           uint64(v.primary_pages),
			VirtualBytes:    uint64(v.primary_virtual_bytes),
			ResidentBytes:   uint64(v.primary_resident_bytes),
			CompressedPages: uint64(v.primary_compressed_pages),
			CompressedBytes: uint64(v.primary_compressed_bytes),
			ImageBytes:      uint64(v.primary_image_bytes),
		},
		Alternate: ScreenMemoryUsage{
			Pages:           uint64(v.alternate_pages),
			VirtualBytes:    uint64(v.alternate_virtual_bytes),
			ResidentBytes:   uint64(v.alternate_resident_bytes),
			CompressedPages: uint64(v.alternate_compressed_pages),
			CompressedBytes: uint64(v.alternate_compressed_bytes),
			ImageBytes:      uint64(v.alternate_image_bytes),
		},
	}, nil
}

// Mode returns the current value of a terminal mode. It does not
// allocate, so it is cheap enough to call for every key.
func (t *Terminal) Mode(mode Mode) (bool, error) {
	config := C.GhosttyTerminalModeConfig{mode: C.GhosttyMode(mode)}
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_MODE,
		unsafe.Pointer(&config),
	)); err != nil {
		return false, err
	}
	return bool(config.value), nil
}

// ModifyOtherKeysState2 reports whether the program running in the
// terminal has turned on xterm's modifyOtherKeys state 2. In this state
// the program expects modified keys that the legacy encoding can't tell
// apart, such as Ctrl+Enter, Shift+Enter or Ctrl+Tab, to arrive as
// `CSI 27 ; mods ; code ~`.
//
// The state starts off. The program turns it on with `CSI > 4 ; 2 m`.
// These turn it off:
//
//   - `CSI > 4 ; Pv m` for any Pv other than 2, and `CSI > 4 m`
//   - `CSI > m`
//   - `CSI > 0 m`, `CSI > 1 m` or `CSI > 2 m`, with or without a second
//     parameter. xterm would leave the state alone for these; Ghostty
//     clears it.
//   - `CSI > Ps n`, for any Ps
//   - a soft reset, DECSTR (`CSI ! p`)
//   - a full reset, RIS (`ESC c`) or [Terminal.Reset]
//
// These leave it alone: `CSI > 3 m`, `CSI > 5 m` and higher, any
// `CSI > … m` with three or more parameters, and a switch between the
// primary and alternate screens. A terminal restored from a snapshot
// has the state it had when the snapshot was taken.
//
// [KeyEncoder.SetFromTerminal] already copies this state into
// [KeyEncoderOptModifyOtherKeysState2], so a caller that only encodes
// keys does not need to read it. Read it when a choice the encoder does
// not make depends on it, such as whether to turn on
// [KeyEncoderOptWin32Input]: a program that asked for this state, and
// not for the Kitty keyboard protocol, expects the `CSI 27` forms rather
// than Windows key records.
//
// It does not allocate, so it is cheap enough to call for every key.
func (t *Terminal) ModifyOtherKeysState2() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_MODIFY_OTHER_KEYS_STATE_2,
		unsafe.Pointer(&v),
	)); err != nil {
		return false, err
	}
	return bool(v), nil
}

// MouseTracking reports whether any mouse tracking mode is active.
func (t *Terminal) MouseTracking() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_MOUSE_TRACKING, unsafe.Pointer(&v))); err != nil {
		return false, err
	}
	return bool(v), nil
}

// MouseShape returns the mouse pointer shape requested through OSC 22 by the
// program running in the terminal. The initial shape is [MouseShapeText].
// This value does not include changes made by the host application, such as
// showing a hand when the pointer is over a link.
func (t *Terminal) MouseShape() (MouseShape, error) {
	var v C.GhosttyMouseShape
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_MOUSE_SHAPE, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return MouseShape(v), nil
}

// MouseShiftCapture reports whether the program running in the terminal
// wants mouse events with shift held, as set by XTSHIFTESCAPE
// (`CSI > Ps s`). When capture is false, shift should bypass mouse
// tracking, for example so the user can select text.
//
// ok is false until the program sets it, so a caller can tell "never
// set" apart from an explicit `CSI > 0 s` and apply its own default.
func (t *Terminal) MouseShiftCapture() (capture bool, ok bool, err error) {
	var v C.bool
	result := C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_MOUSE_SHIFT_CAPTURE,
		unsafe.Pointer(&v),
	)
	// Check for "no value" before converting the result to an error, so
	// that this common case does not allocate.
	if result == C.GHOSTTY_NO_VALUE {
		return false, false, nil
	}
	if err = resultError(result); err != nil {
		return false, false, err
	}
	return bool(v), true, nil
}

// Pwd returns the terminal's current working directory as set by
// escape sequences (e.g. OSC 7). Returns an empty string if unset.
// The returned string is copied; it remains valid after subsequent
// calls to VTWrite or Reset.
func (t *Terminal) Pwd() (string, error) {
	var s C.GhosttyString
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_PWD, unsafe.Pointer(&s))); err != nil {
		return "", err
	}
	return C.GoStringN((*C.char)(unsafe.Pointer(s.ptr)), C.int(s.len)), nil
}

// Rows returns the terminal height in cells.
func (t *Terminal) Rows() (uint16, error) {
	var v C.uint16_t
	if err := resultError(C.terminal_get_noescape(t.ptr,
		C.GHOSTTY_TERMINAL_DATA_ROWS,
		unsafe.Pointer(&v),
	)); err != nil {
		return 0, err
	}
	return uint16(v), nil
}

// Selection returns the active screen selection. It returns nil when
// there is no active selection.
//
// The returned selection contains borrowed grid references into terminal
// internals. Any later mutating terminal operation may invalidate them, so
// callers should read and cache needed data immediately.
func (t *Terminal) Selection() (*Selection, error) {
	var cs C.GhosttySelection
	result := C.ghostty_terminal_get(t.ptr,
		C.GHOSTTY_TERMINAL_DATA_SELECTION,
		unsafe.Pointer(&cs),
	)
	// Check for "no value" before converting the result to an error, so
	// that this common case does not allocate.
	if result == C.GHOSTTY_NO_VALUE {
		return nil, nil
	}
	if err := resultError(result); err != nil {
		return nil, err
	}

	sel := selectionFromC(cs)
	return &sel, nil
}

// Scrollbar returns the scrollbar state for the terminal viewport.
// This may be expensive to calculate depending on the viewport position;
// call only as needed.
func (t *Terminal) Scrollbar() (Scrollbar, error) {
	var v C.GhosttyTerminalScrollbar
	if err := resultError(C.ghostty_terminal_get(t.ptr, C.GHOSTTY_TERMINAL_DATA_SCROLLBAR, unsafe.Pointer(&v))); err != nil {
		return Scrollbar{}, err
	}
	return Scrollbar{
		Total:  uint64(v.total),
		Offset: uint64(v.offset),
		Len:    uint64(v.len),
	}, nil
}

// ScrollbackRows returns the number of scrollback rows (total rows
// minus viewport rows).
func (t *Terminal) ScrollbackRows() (uint, error) {
	var v C.size_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_SCROLLBACK_ROWS, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return uint(v), nil
}

// ScrollbackMaxBytes returns the configured approximate scrollback byte
// limit. Nil means the byte limit is unlimited.
func (t *Terminal) ScrollbackMaxBytes() (*uint, error) {
	return t.getOptionalSize(C.GHOSTTY_TERMINAL_DATA_SCROLLBACK_MAX_BYTES)
}

// ScrollbackMaxLines returns the configured approximate physical line
// limit. Nil means the line limit is unlimited.
func (t *Terminal) ScrollbackMaxLines() (*uint, error) {
	return t.getOptionalSize(C.GHOSTTY_TERMINAL_DATA_SCROLLBACK_MAX_LINES)
}

// Title returns the terminal title as set by escape sequences
// (e.g. OSC 0/2). Returns an empty string if unset. The returned
// string is copied; it remains valid after subsequent calls to
// VTWrite or Reset.
func (t *Terminal) Title() (string, error) {
	var s C.GhosttyString
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_TITLE, unsafe.Pointer(&s))); err != nil {
		return "", err
	}
	return C.GoStringN((*C.char)(unsafe.Pointer(s.ptr)), C.int(s.len)), nil
}

// TotalRows returns the total number of rows in the active screen
// including scrollback.
func (t *Terminal) TotalRows() (uint, error) {
	var v C.size_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_TOTAL_ROWS, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return uint(v), nil
}

// VTGround reports whether VT processing is at the stateless point between
// UTF-8 codepoints and terminal sequences. Out-of-band VT data can be safely
// inserted while this returns true.
func (t *Terminal) VTGround() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_VT_GROUND,
		unsafe.Pointer(&v),
	)); err != nil {
		return false, err
	}
	return bool(v), nil
}

// VTProcessingError reports whether VT processing has ever encountered a
// non-gracefully handled failure that may have prevented a semantic update.
// Reset does not clear this informational flag.
func (t *Terminal) VTProcessingError() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(
		t.ptr,
		C.GHOSTTY_TERMINAL_DATA_VT_PROCESSING_ERROR,
		unsafe.Pointer(&v),
	)); err != nil {
		return false, err
	}
	return bool(v), nil
}

// ViewportActive reports whether the viewport is pinned to the active
// terminal area. It returns false when the user has scrolled into history.
func (t *Terminal) ViewportActive() (bool, error) {
	var v C.bool
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_VIEWPORT_ACTIVE, unsafe.Pointer(&v))); err != nil {
		return false, err
	}
	return bool(v), nil
}

// WidthPx returns the total terminal width in pixels
// (cols * cell_width_px as set by Resize).
func (t *Terminal) WidthPx() (uint32, error) {
	var v C.uint32_t
	if err := resultError(C.terminal_get_noescape(t.ptr, C.GHOSTTY_TERMINAL_DATA_WIDTH_PX, unsafe.Pointer(&v))); err != nil {
		return 0, err
	}
	return uint32(v), nil
}

// getColorRGB is a helper that reads a single ColorRGB value from the
// terminal. Returns nil (without error) when the result is NO_VALUE.
func (t *Terminal) getColorRGB(data C.GhosttyTerminalData) (*ColorRGB, error) {
	var c C.GhosttyColorRgb
	result := C.terminal_get_noescape(t.ptr, data, unsafe.Pointer(&c))
	// Check for "no value" before converting the result to an error, so
	// that this common case does not allocate.
	if result == C.GHOSTTY_NO_VALUE {
		return nil, nil
	}
	if err := resultError(result); err != nil {
		return nil, err
	}
	return &ColorRGB{R: uint8(c.r), G: uint8(c.g), B: uint8(c.b)}, nil
}

// getPalette is a helper that reads a full 256-color palette from the
// terminal.
func (t *Terminal) getPalette(data C.GhosttyTerminalData) (*Palette, error) {
	var cp [PaletteSize]C.GhosttyColorRgb
	if err := resultError(C.terminal_get_noescape(t.ptr, data, unsafe.Pointer(&cp[0]))); err != nil {
		return nil, err
	}
	var p Palette
	for i, c := range cp {
		p[i] = ColorRGB{R: uint8(c.r), G: uint8(c.g), B: uint8(c.b)}
	}
	return &p, nil
}

// getOptionalSize reads a size_t terminal value that uses NO_VALUE to mean
// unlimited.
func (t *Terminal) getOptionalSize(data C.GhosttyTerminalData) (*uint, error) {
	var v C.size_t
	result := C.terminal_get_noescape(t.ptr, data, unsafe.Pointer(&v))
	// Check for "no value" before converting the result to an error, so
	// that this common case does not allocate.
	if result == C.GHOSTTY_NO_VALUE {
		return nil, nil
	}
	if err := resultError(result); err != nil {
		return nil, err
	}
	value := uint(v)
	return &value, nil
}
