package libghostty

// Mouse encoder — encodes mouse events into terminal escape sequences.
// Wraps the C APIs from mouse/encoder.h.

/*
#include <ghostty/vt.h>

// Helper to create a properly initialized GhosttyMouseEncoderSize (sized struct).
static inline GhosttyMouseEncoderSize init_mouse_encoder_size() {
	GhosttyMouseEncoderSize s = {0};
	s.size = sizeof(GhosttyMouseEncoderSize);
	return s;
}
*/
import "C"

import "unsafe"

// MouseEncoder encodes mouse events into terminal escape sequences,
// supporting X10, UTF-8, SGR, URxvt, and SGR-Pixels mouse protocols.
// It maintains mutable encoder state and is not safe for concurrent
// use.
//
// Basic usage:
//  1. Create an encoder with NewMouseEncoder.
//  2. Configure options with the Set* methods or SetFromTerminal.
//  3. Create mouse events, encode them with Encode, and free them.
//  4. Free the encoder with Close when done.
//
// C: GhosttyMouseEncoder
type MouseEncoder struct {
	ptr C.GhosttyMouseEncoder
}

// MouseTrackingMode selects which mouse events the terminal tracks.
//
// C: GhosttyMouseTrackingMode
type MouseTrackingMode int

const (
	// MouseTrackingNone disables mouse reporting.
	MouseTrackingNone MouseTrackingMode = C.GHOSTTY_MOUSE_TRACKING_NONE

	// MouseTrackingX10 enables X10 mouse mode.
	MouseTrackingX10 MouseTrackingMode = C.GHOSTTY_MOUSE_TRACKING_X10

	// MouseTrackingNormal enables normal mouse mode (button press/release only).
	MouseTrackingNormal MouseTrackingMode = C.GHOSTTY_MOUSE_TRACKING_NORMAL

	// MouseTrackingButton enables button-event tracking mode.
	MouseTrackingButton MouseTrackingMode = C.GHOSTTY_MOUSE_TRACKING_BUTTON

	// MouseTrackingAny enables any-event tracking mode.
	MouseTrackingAny MouseTrackingMode = C.GHOSTTY_MOUSE_TRACKING_ANY
)

// MouseFormat selects the wire format for mouse escape sequences.
//
// C: GhosttyMouseFormat
type MouseFormat int

const (
	MouseFormatX10       MouseFormat = C.GHOSTTY_MOUSE_FORMAT_X10
	MouseFormatUTF8      MouseFormat = C.GHOSTTY_MOUSE_FORMAT_UTF8
	MouseFormatSGR       MouseFormat = C.GHOSTTY_MOUSE_FORMAT_SGR
	MouseFormatURxvt     MouseFormat = C.GHOSTTY_MOUSE_FORMAT_URXVT
	MouseFormatSGRPixels MouseFormat = C.GHOSTTY_MOUSE_FORMAT_SGR_PIXELS
)

// MouseEncoderSize describes the rendered terminal geometry used to
// convert surface-space positions into encoded coordinates.
//
// C: GhosttyMouseEncoderSize
type MouseEncoderSize struct {
	// ScreenWidth is the full screen width in pixels.
	ScreenWidth uint32

	// ScreenHeight is the full screen height in pixels.
	ScreenHeight uint32

	// CellWidth is the cell width in pixels. Must be non-zero.
	CellWidth uint32

	// CellHeight is the cell height in pixels. Must be non-zero.
	CellHeight uint32

	// PaddingTop is the top padding in pixels.
	PaddingTop uint32

	// PaddingBottom is the bottom padding in pixels.
	PaddingBottom uint32

	// PaddingRight is the right padding in pixels.
	PaddingRight uint32

	// PaddingLeft is the left padding in pixels.
	PaddingLeft uint32
}

// MouseEncoderOption identifies a mouse encoder configuration option.
// Each one has its own setter on [MouseEncoder].
//
// C: GhosttyMouseEncoderOption
type MouseEncoderOption int

const (
	// MouseEncoderOptEvent sets the mouse tracking mode
	// (value: MouseTrackingMode).
	MouseEncoderOptEvent MouseEncoderOption = C.GHOSTTY_MOUSE_ENCODER_OPT_EVENT

	// MouseEncoderOptFormat sets the mouse output format
	// (value: MouseFormat).
	MouseEncoderOptFormat MouseEncoderOption = C.GHOSTTY_MOUSE_ENCODER_OPT_FORMAT

	// MouseEncoderOptSize sets the renderer size context
	// (value: MouseEncoderSize).
	MouseEncoderOptSize MouseEncoderOption = C.GHOSTTY_MOUSE_ENCODER_OPT_SIZE

	// MouseEncoderOptAnyButtonPressed sets whether any mouse button
	// is currently pressed (value: bool).
	MouseEncoderOptAnyButtonPressed MouseEncoderOption = C.GHOSTTY_MOUSE_ENCODER_OPT_ANY_BUTTON_PRESSED

	// MouseEncoderOptTrackLastCell sets whether motion events that
	// stay in the same cell are skipped (value: bool). See
	// [MouseEncoder.SetTrackLastCell].
	MouseEncoderOptTrackLastCell MouseEncoderOption = C.GHOSTTY_MOUSE_ENCODER_OPT_TRACK_LAST_CELL
)

// NewMouseEncoder creates a new mouse encoder with default options.
// The encoder must be freed with Close when no longer needed.
func NewMouseEncoder() (*MouseEncoder, error) {
	var ptr C.GhosttyMouseEncoder
	if err := resultError(C.ghostty_mouse_encoder_new(nil, &ptr)); err != nil {
		return nil, err
	}
	return &MouseEncoder{ptr: ptr}, nil
}

// Close frees the underlying mouse encoder handle. After this call,
// the encoder must not be used, except that calling Close again is a
// safe no-op.
func (enc *MouseEncoder) Close() {
	if enc == nil || enc.ptr == nil {
		return
	}
	C.ghostty_mouse_encoder_free(enc.ptr)
	enc.ptr = nil
}

// SetTrackingMode sets which mouse events the encoder reports. If
// the mode is different from the current one, the encoder also
// forgets the cell remembered by [MouseEncoder.SetTrackLastCell].
func (enc *MouseEncoder) SetTrackingMode(mode MouseTrackingMode) error {
	v := C.GhosttyMouseTrackingMode(mode)
	return resultError(C.ghostty_mouse_encoder_set(enc.ptr, C.GHOSTTY_MOUSE_ENCODER_OPT_EVENT, unsafe.Pointer(&v)))
}

// SetFormat sets the format the encoder writes mouse events in. If
// the format is different from the current one, the encoder also
// forgets the cell remembered by [MouseEncoder.SetTrackLastCell].
func (enc *MouseEncoder) SetFormat(format MouseFormat) error {
	v := C.GhosttyMouseFormat(format)
	return resultError(C.ghostty_mouse_encoder_set(enc.ptr, C.GHOSTTY_MOUSE_ENCODER_OPT_FORMAT, unsafe.Pointer(&v)))
}

// SetSize sets the screen and cell size the encoder uses to turn
// pixel positions into cells.
//
// If the size is different from the current one, the encoder also
// forgets the cell remembered by [MouseEncoder.SetTrackLastCell].
// Setting the same size again has no effect, so it is fine to call
// SetSize before every event.
func (enc *MouseEncoder) SetSize(s MouseEncoderSize) error {
	cs := C.init_mouse_encoder_size()
	cs.screen_width = C.uint32_t(s.ScreenWidth)
	cs.screen_height = C.uint32_t(s.ScreenHeight)
	cs.cell_width = C.uint32_t(s.CellWidth)
	cs.cell_height = C.uint32_t(s.CellHeight)
	cs.padding_top = C.uint32_t(s.PaddingTop)
	cs.padding_bottom = C.uint32_t(s.PaddingBottom)
	cs.padding_right = C.uint32_t(s.PaddingRight)
	cs.padding_left = C.uint32_t(s.PaddingLeft)
	return resultError(C.ghostty_mouse_encoder_set(enc.ptr, C.GHOSTTY_MOUSE_ENCODER_OPT_SIZE, unsafe.Pointer(&cs)))
}

// SetAnyButtonPressed sets whether any mouse button is currently
// pressed.
func (enc *MouseEncoder) SetAnyButtonPressed(pressed bool) error {
	v := C.bool(pressed)
	return resultError(C.ghostty_mouse_encoder_set(enc.ptr, C.GHOSTTY_MOUSE_ENCODER_OPT_ANY_BUTTON_PRESSED, unsafe.Pointer(&v)))
}

// SetTrackLastCell sets whether the encoder skips motion events that
// stay in the same cell. It is off by default, but most hosts should
// turn it on.
//
// When it is on, the encoder remembers the cell of the last event it
// reported. A motion event in that same cell produces no output, so
// the program only hears about motion when the pointer moves to a new
// cell. This matches xterm and Ghostty, and it is what most programs
// expect. Some programs treat any motion during a click as a drag, so
// without this a click with a slightly unsteady pointer may not count
// as a click.
//
// The encoder forgets the remembered cell, and reports the next motion
// event wherever it is, when any of these happen:
//
//   - The tracking mode, format or size changes.
//   - SetTrackLastCell(false) is called.
//   - [MouseEncoder.Reset] is called.
//
// Setting the tracking mode, format or size to the value it already
// has is not a change. This means a host can call
// [MouseEncoder.SetFromTerminal] and [MouseEncoder.SetSize] before
// every event without losing the remembered cell.
//
// This setting has no effect with [MouseFormatSGRPixels]. That format
// reports positions in pixels, so it reports every motion event.
func (enc *MouseEncoder) SetTrackLastCell(track bool) error {
	v := C.bool(track)
	return resultError(C.ghostty_mouse_encoder_set(enc.ptr, C.GHOSTTY_MOUSE_ENCODER_OPT_TRACK_LAST_CELL, unsafe.Pointer(&v)))
}

// SetFromTerminal copies the terminal's current mouse tracking mode
// and format into the encoder. It does not change the size or whether
// a button is pressed.
//
// If the mode or format is different from the encoder's, the encoder
// also forgets the cell remembered by [MouseEncoder.SetTrackLastCell].
// If both are the same, nothing changes, so it is fine to call
// SetFromTerminal before every event.
//
// The encoder and the terminal must not be used by another goroutine
// during this call.
func (enc *MouseEncoder) SetFromTerminal(t *Terminal) error {
	return resultError(C.ghostty_mouse_encoder_set_from_terminal(enc.ptr, t.ptr))
}

// Reset clears the encoder's internal state, such as the cell
// remembered by [MouseEncoder.SetTrackLastCell].
func (enc *MouseEncoder) Reset() error {
	return resultError(C.ghostty_mouse_encoder_reset(enc.ptr))
}

// Encode encodes a mouse event into a terminal escape sequence and
// returns the result as a byte slice. Not all mouse events produce
// output; in that case, a nil slice and nil error are returned.
func (enc *MouseEncoder) Encode(event *MouseEvent) ([]byte, error) {
	// Most mouse escape sequences fit in 128 bytes. Try with a stack
	// buffer first; fall back to a larger heap allocation if needed.
	var buf [128]byte
	var outLen C.size_t
	result := C.ghostty_mouse_encoder_encode(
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
		if err := resultError(C.ghostty_mouse_encoder_encode(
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
