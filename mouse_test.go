package libghostty

import (
	"errors"
	"slices"
	"testing"
)

func TestMouseEventNewClose(t *testing.T) {
	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()
}

func TestMouseEventAction(t *testing.T) {
	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetAction(MouseActionPress)
	if got := ev.Action(); got != MouseActionPress {
		t.Fatalf("expected MouseActionPress, got %d", got)
	}

	ev.SetAction(MouseActionRelease)
	if got := ev.Action(); got != MouseActionRelease {
		t.Fatalf("expected MouseActionRelease, got %d", got)
	}

	ev.SetAction(MouseActionMotion)
	if got := ev.Action(); got != MouseActionMotion {
		t.Fatalf("expected MouseActionMotion, got %d", got)
	}
}

func TestMouseEventButton(t *testing.T) {
	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetButton(MouseButtonLeft)
	btn, ok := ev.Button()
	if !ok {
		t.Fatal("expected button to be set")
	}
	if btn != MouseButtonLeft {
		t.Fatalf("expected MouseButtonLeft, got %d", btn)
	}

	ev.ClearButton()
	_, ok = ev.Button()
	if ok {
		t.Fatal("expected button to be cleared")
	}
}

func TestMouseEventMods(t *testing.T) {
	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	ev.SetMods(ModCtrl | ModShift)
	if got := ev.Mods(); got != ModCtrl|ModShift {
		t.Fatalf("expected Ctrl|Shift, got %d", got)
	}
}

func TestMouseEventPosition(t *testing.T) {
	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	pos := MousePosition{X: 10.5, Y: 20.75}
	ev.SetPosition(pos)
	got := ev.Position()
	if got.X != pos.X || got.Y != pos.Y {
		t.Fatalf("expected %+v, got %+v", pos, got)
	}
}

func TestMouseEncoderNewClose(t *testing.T) {
	enc, err := NewMouseEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
}

func TestMouseEncoderEncodeNormalSGR(t *testing.T) {
	enc, err := NewMouseEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	// Configure for normal tracking with SGR format.
	enc.SetTrackingMode(MouseTrackingNormal)
	enc.SetFormat(MouseFormatSGR)
	enc.SetSize(MouseEncoderSize{
		ScreenWidth:  640,
		ScreenHeight: 480,
		CellWidth:    8,
		CellHeight:   16,
	})

	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	// Left button press at cell (1,1) — position (0,0) in pixels.
	ev.SetAction(MouseActionPress)
	ev.SetButton(MouseButtonLeft)
	ev.SetPosition(MousePosition{X: 0, Y: 0})

	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("expected non-empty output for mouse press")
	}
	// SGR press format: \x1b[<0;1;1M
	expected := "\x1b[<0;1;1M"
	if string(out) != expected {
		t.Fatalf("expected %q, got %q", expected, string(out))
	}
}

func TestMouseEncoderReset(t *testing.T) {
	enc, err := NewMouseEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	// Should not panic.
	enc.Reset()
}

func TestMouseEncoderSetFromTerminal(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	enc, err := NewMouseEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	// Should not panic.
	enc.SetFromTerminal(term)
}

// TestMouseEventSetterErrors checks that setters report what libghostty rejects
// and leave the event unchanged.
func TestMouseEventSetterErrors(t *testing.T) {
	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	if err := ev.SetAction(MouseActionRelease); err != nil {
		t.Fatal(err)
	}
	if err := ev.SetAction(MouseAction(99)); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
	if got := ev.Action(); got != MouseActionRelease {
		t.Fatalf("expected rejected action to be ignored, got %d", got)
	}

	if err := ev.SetButton(MouseButton(99)); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
}

// TestMouseEventButtonNoValue checks that having no button is reported as
// ok=false rather than an error. C reports it with GHOSTTY_NO_VALUE.
func TestMouseEventButtonNoValue(t *testing.T) {
	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	defer ev.Close()

	if _, ok := ev.Button(); ok {
		t.Fatal("expected a new event to have no button")
	}
	if err := ev.SetButton(MouseButtonRight); err != nil {
		t.Fatal(err)
	}
	if got, ok := ev.Button(); !ok || got != MouseButtonRight {
		t.Fatalf("Button() = %d, %v", got, ok)
	}
	if err := ev.ClearButton(); err != nil {
		t.Fatal(err)
	}
	if _, ok := ev.Button(); ok {
		t.Fatal("expected ClearButton to remove the button")
	}
}

// TestMouseEncoderSetterErrors checks that encoder options report invalid
// values.
func TestMouseEncoderSetterErrors(t *testing.T) {
	enc, err := NewMouseEncoder()
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()

	if err := enc.SetTrackingMode(MouseTrackingMode(99)); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
	if err := enc.SetFormat(MouseFormat(99)); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected invalid value, got %v", err)
	}
	if err := enc.SetAnyButtonPressed(true); err != nil {
		t.Fatal(err)
	}
	if err := enc.SetTrackLastCell(true); err != nil {
		t.Fatal(err)
	}
	if err := enc.Reset(); err != nil {
		t.Fatal(err)
	}
}

// testEncoderSize is the encoder size used by the SetTrackLastCell tests.
// It describes an 80x24 grid of 8x16 pixel cells, the same size as the
// terminal those tests create. Cell (3,2) covers x from 16 to 23 and y from
// 16 to 31.
var testEncoderSize = MouseEncoderSize{
	ScreenWidth:  640,
	ScreenHeight: 384,
	CellWidth:    8,
	CellHeight:   16,
}

// setupTrackLastCell returns a terminal, an encoder and an event for the
// SetTrackLastCell tests. The terminal reports all motion (mode 1003) in SGR
// format (mode 1006), and the encoder has SetTrackLastCell turned on. All
// three are closed when the test ends.
func setupTrackLastCell(t *testing.T) (*Terminal, *MouseEncoder, *MouseEvent) {
	t.Helper()

	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(term.Close)
	term.VTWrite([]byte("\x1b[?1003h\x1b[?1006h"))

	enc, err := NewMouseEncoder()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(enc.Close)
	if err := enc.SetTrackLastCell(true); err != nil {
		t.Fatal(err)
	}

	ev, err := NewMouseEvent()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ev.Close)

	return term, enc, ev
}

// syncEncoder copies the terminal's mouse settings and the given size into
// the encoder. Many hosts do this before every event, whether or not
// anything has changed.
func syncEncoder(t *testing.T, enc *MouseEncoder, term *Terminal, size MouseEncoderSize) {
	t.Helper()
	if err := enc.SetFromTerminal(term); err != nil {
		t.Fatal(err)
	}
	if err := enc.SetSize(size); err != nil {
		t.Fatal(err)
	}
}

// encodeMouse encodes ev and returns the output, or nil if there is none.
// It fails the test if encoding returns an error.
func encodeMouse(t *testing.T, enc *MouseEncoder, ev *MouseEvent) []byte {
	t.Helper()
	out, err := enc.Encode(ev)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// setHover turns ev into a motion event with no button held, at pixel
// position (x, y).
func setHover(t *testing.T, ev *MouseEvent, x, y float32) {
	t.Helper()
	if err := ev.SetAction(MouseActionMotion); err != nil {
		t.Fatal(err)
	}
	if err := ev.ClearButton(); err != nil {
		t.Fatal(err)
	}
	ev.SetPosition(MousePosition{X: x, Y: y})
}

// TestMouseEncoderTrackLastCellSyncEachEvent checks that syncing the encoder
// before each event does not undo SetTrackLastCell when nothing has changed.
// Four motion events in one cell should produce one report.
func TestMouseEncoderTrackLastCellSyncEachEvent(t *testing.T) {
	term, enc, ev := setupTrackLastCell(t)

	// Every position is inside cell (3,2).
	positions := []MousePosition{
		{X: 17, Y: 17},
		{X: 18, Y: 20},
		{X: 20, Y: 24},
		{X: 23, Y: 31},
	}

	var got []string
	for _, pos := range positions {
		syncEncoder(t, enc, term, testEncoderSize)
		setHover(t, ev, pos.X, pos.Y)
		if out := encodeMouse(t, enc, ev); out != nil {
			got = append(got, string(out))
		}
	}

	want := []string{"\x1b[<35;3;2M"}
	if !slices.Equal(got, want) {
		t.Fatalf("reports = %q, want %q", got, want)
	}
}

// TestMouseEncoderTrackLastCellClick checks a click where the pointer moves
// slightly but stays in one cell: a press, two drags, a release and two
// hovers, with the encoder synced before each. Only the press and the
// release should be reported. Some programs treat a drag during a click as
// a different gesture and ignore the click, so the extra drags matter.
func TestMouseEncoderTrackLastCellClick(t *testing.T) {
	term, enc, ev := setupTrackLastCell(t)

	// step is one mouse event. hasButton sets the left button on the
	// event, and held is what the host reports to SetAnyButtonPressed.
	type step struct {
		action    MouseAction
		hasButton bool
		held      bool
		pos       MousePosition
	}
	steps := []step{
		{action: MouseActionPress, hasButton: true, held: true, pos: MousePosition{X: 17, Y: 17}},
		{action: MouseActionMotion, hasButton: true, held: true, pos: MousePosition{X: 18, Y: 18}},
		{action: MouseActionMotion, hasButton: true, held: true, pos: MousePosition{X: 19, Y: 19}},
		{action: MouseActionRelease, hasButton: true, held: false, pos: MousePosition{X: 19, Y: 19}},
		{action: MouseActionMotion, hasButton: false, held: false, pos: MousePosition{X: 20, Y: 20}},
		{action: MouseActionMotion, hasButton: false, held: false, pos: MousePosition{X: 21, Y: 21}},
	}

	var got []string
	for _, s := range steps {
		syncEncoder(t, enc, term, testEncoderSize)

		// The encoder uses this to tell a drag from a hover. SetFromTerminal
		// does not set it, so the host sets it for each event.
		if err := enc.SetAnyButtonPressed(s.held); err != nil {
			t.Fatal(err)
		}
		if err := ev.SetAction(s.action); err != nil {
			t.Fatal(err)
		}
		if s.hasButton {
			if err := ev.SetButton(MouseButtonLeft); err != nil {
				t.Fatal(err)
			}
		} else if err := ev.ClearButton(); err != nil {
			t.Fatal(err)
		}
		ev.SetPosition(s.pos)

		if out := encodeMouse(t, enc, ev); out != nil {
			got = append(got, string(out))
		}
	}

	want := []string{"\x1b[<0;3;2M", "\x1b[<0;3;2m"}
	if !slices.Equal(got, want) {
		t.Fatalf("reports = %q, want %q", got, want)
	}
}

// TestMouseEncoderTrackLastCellTerminalChange checks that when the terminal
// changes its tracking mode or format, SetFromTerminal makes the encoder
// forget the last cell. The next motion is reported even though it is in
// the same cell.
func TestMouseEncoderTrackLastCellTerminalChange(t *testing.T) {
	tests := []struct {
		name string
		// seq is written to the terminal between the two motion events.
		seq string
		// want is the second report, in the new mode or format.
		want string
	}{
		// Mode 1002 reports motion only while a button is held.
		{name: "tracking mode", seq: "\x1b[?1002h", want: "\x1b[<32;3;2M"},

		// Mode 1015 is the URxvt format, which reports cells. SGR-Pixels
		// would not work for this test, because it reports every motion
		// event whether or not the cell is remembered.
		{name: "format", seq: "\x1b[?1015h", want: "\x1b[64;3;2M"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, enc, ev := setupTrackLastCell(t)

			// Use a drag, which every mode in this test reports.
			if err := enc.SetAnyButtonPressed(true); err != nil {
				t.Fatal(err)
			}
			if err := ev.SetAction(MouseActionMotion); err != nil {
				t.Fatal(err)
			}
			if err := ev.SetButton(MouseButtonLeft); err != nil {
				t.Fatal(err)
			}

			syncEncoder(t, enc, term, testEncoderSize)
			ev.SetPosition(MousePosition{X: 17, Y: 17})
			if out := encodeMouse(t, enc, ev); string(out) != "\x1b[<32;3;2M" {
				t.Fatalf("first report = %q", out)
			}

			term.VTWrite([]byte(tt.seq))
			syncEncoder(t, enc, term, testEncoderSize)
			ev.SetPosition(MousePosition{X: 18, Y: 18})
			if out := encodeMouse(t, enc, ev); string(out) != tt.want {
				t.Fatalf("second report = %q, want %q", out, tt.want)
			}
		})
	}
}

// TestMouseEncoderTrackLastCellSizeChange checks that a new size makes the
// encoder forget the last cell. The next motion is reported even though it
// is in the same cell.
func TestMouseEncoderTrackLastCellSizeChange(t *testing.T) {
	term, enc, ev := setupTrackLastCell(t)

	syncEncoder(t, enc, term, testEncoderSize)
	setHover(t, ev, 17, 17)
	if out := encodeMouse(t, enc, ev); string(out) != "\x1b[<35;3;2M" {
		t.Fatalf("first report = %q", out)
	}

	// Add one column to the screen. The cells are the same size, so
	// (18,18) is still in cell (3,2).
	resized := testEncoderSize
	resized.ScreenWidth += testEncoderSize.CellWidth
	syncEncoder(t, enc, term, resized)
	setHover(t, ev, 18, 18)
	if out := encodeMouse(t, enc, ev); string(out) != "\x1b[<35;3;2M" {
		t.Fatalf("second report = %q, want a report after the size change", out)
	}
}
