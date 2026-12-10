package libghostty

import (
	"strings"
	"testing"
	"unsafe"
)

func TestTerminalColsRows(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	cols, err := term.Cols()
	if err != nil {
		t.Fatal(err)
	}
	if cols != 80 {
		t.Fatalf("expected 80 cols, got %d", cols)
	}

	rows, err := term.Rows()
	if err != nil {
		t.Fatal(err)
	}
	if rows != 24 {
		t.Fatalf("expected 24 rows, got %d", rows)
	}

	// Resize and verify.
	if err := term.Resize(120, 40, 8, 16); err != nil {
		t.Fatal(err)
	}
	cols, _ = term.Cols()
	rows, _ = term.Rows()
	if cols != 120 || rows != 40 {
		t.Fatalf("expected 120x40 after resize, got %dx%d", cols, rows)
	}
}

func TestTerminalCursorPosition(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// Cursor starts at 0,0.
	x, err := term.CursorX()
	if err != nil {
		t.Fatal(err)
	}
	y, err := term.CursorY()
	if err != nil {
		t.Fatal(err)
	}
	if x != 0 || y != 0 {
		t.Fatalf("expected cursor at 0,0, got %d,%d", x, y)
	}

	// Move cursor to col 5, row 3 (1-indexed in VT: CSI 4;6H).
	term.VTWrite([]byte("\x1b[4;6H"))
	x, _ = term.CursorX()
	y, _ = term.CursorY()
	if x != 5 || y != 3 {
		t.Fatalf("expected cursor at 5,3, got %d,%d", x, y)
	}
}

func TestTerminalTitle(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// Set title via SetTitle and read it back.
	if err := term.SetTitle("hello"); err != nil {
		t.Fatal(err)
	}
	title, err := term.Title()
	if err != nil {
		t.Fatal(err)
	}
	if title != "hello" {
		t.Fatalf("expected title %q, got %q", "hello", title)
	}

	// Set title via VT escape and read back.
	term.VTWrite([]byte("\x1b]2;world\x07"))
	title, _ = term.Title()
	if title != "world" {
		t.Fatalf("expected title %q, got %q", "world", title)
	}
}

func TestTerminalPwd(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	if err := term.SetPwd("/home/user"); err != nil {
		t.Fatal(err)
	}
	pwd, err := term.Pwd()
	if err != nil {
		t.Fatal(err)
	}
	if pwd != "/home/user" {
		t.Fatalf("expected pwd %q, got %q", "/home/user", pwd)
	}
}

func TestTerminalSelection(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// No selection is active initially.
	sel, err := term.Selection()
	if err != nil {
		t.Fatal(err)
	}
	if sel != nil {
		t.Fatal("expected nil selection before setting")
	}

	start, err := term.GridRef(Point{Tag: PointTagActive, X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	end, err := term.GridRef(Point{Tag: PointTagActive, X: 1, Y: 0})
	if err != nil {
		t.Fatal(err)
	}

	if err := term.SetSelection(&Selection{Start: *start, End: *end}); err != nil {
		t.Fatal(err)
	}
	sel, err = term.Selection()
	if err != nil {
		t.Fatal(err)
	}
	if sel == nil {
		t.Fatal("expected non-nil selection after setting")
	}

	if err := term.SetSelection(nil); err != nil {
		t.Fatal(err)
	}
	sel, err = term.Selection()
	if err != nil {
		t.Fatal(err)
	}
	if sel != nil {
		t.Fatal("expected nil selection after clearing")
	}
}

func TestTerminalTotalScrollbackRows(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24), WithMaxScrollbackLines(100))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	total, err := term.TotalRows()
	if err != nil {
		t.Fatal(err)
	}
	if total < 24 {
		t.Fatalf("expected at least 24 total rows, got %d", total)
	}

	sb, err := term.ScrollbackRows()
	if err != nil {
		t.Fatal(err)
	}
	// Fresh terminal has no scrollback content.
	if sb != 0 {
		t.Fatalf("expected 0 scrollback rows, got %d", sb)
	}
}

func TestTerminalPixelDimensions(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// Before resize with pixel sizes, dimensions are 0.
	if err := term.Resize(80, 24, 10, 20); err != nil {
		t.Fatal(err)
	}
	w, err := term.WidthPx()
	if err != nil {
		t.Fatal(err)
	}
	h, err := term.HeightPx()
	if err != nil {
		t.Fatal(err)
	}
	if w != 800 {
		t.Fatalf("expected width 800px, got %d", w)
	}
	if h != 480 {
		t.Fatalf("expected height 480px, got %d", h)
	}
}

func TestTerminalMouseTracking(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	tracking, err := term.MouseTracking()
	if err != nil {
		t.Fatal(err)
	}
	if tracking {
		t.Fatal("expected no mouse tracking by default")
	}

	// Enable normal mouse tracking.
	term.VTWrite([]byte("\x1b[?1000h"))
	tracking, _ = term.MouseTracking()
	if !tracking {
		t.Fatal("expected mouse tracking after enabling")
	}
}

func TestTerminalViewportActive(t *testing.T) {
	term, err := NewTerminal(WithSize(8, 3), WithMaxScrollbackLines(100))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	active, err := term.ViewportActive()
	if err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("expected fresh terminal viewport to be active")
	}

	// Fill more rows than the viewport can show so that scrolling to the
	// top moves the viewport into history rather than leaving it pinned to
	// the active area.
	term.VTWrite([]byte("alpha\r\nbravo\r\ncharlie\r\ndelta"))

	active, err = term.ViewportActive()
	if err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("expected viewport to remain active after writing")
	}

	term.ScrollViewportTop()
	active, err = term.ViewportActive()
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("expected viewport to be inactive after scrolling into history")
	}

	term.ScrollViewportBottom()
	active, err = term.ViewportActive()
	if err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("expected viewport to be active after scrolling to bottom")
	}
}

func TestTerminalVTProcessingError(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	failed, err := term.VTProcessingError()
	if err != nil {
		t.Fatal(err)
	}
	if failed {
		t.Fatal("expected a fresh terminal to have no VT processing error")
	}
}

func TestTerminalVTGround(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	ground, err := term.VTGround()
	if err != nil {
		t.Fatal(err)
	}
	if !ground {
		t.Fatal("expected a fresh terminal to be at VT ground")
	}

	term.VTWrite([]byte("\x1b[31"))
	ground, err = term.VTGround()
	if err != nil {
		t.Fatal(err)
	}
	if ground {
		t.Fatal("expected an unfinished CSI sequence to be above VT ground")
	}

	term.VTWrite([]byte("m"))
	ground, err = term.VTGround()
	if err != nil {
		t.Fatal(err)
	}
	if !ground {
		t.Fatal("expected a completed CSI sequence to return to VT ground")
	}
}

// TestTerminalCursorSGRStyle checks that the cursor's SGR style follows the
// style for newly printed text.
func TestTerminalCursorSGRStyle(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	style, err := term.CursorSGRStyle()
	if err != nil {
		t.Fatal(err)
	}
	if !style.IsDefault() {
		t.Fatal("expected default SGR style")
	}

	term.VTWrite([]byte("\x1b[1m"))
	style, err = term.CursorSGRStyle()
	if err != nil {
		t.Fatal(err)
	}
	if !style.Bold() {
		t.Fatal("expected bold SGR style")
	}
}

func TestTerminalCursorAtPrompt(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	atPrompt, err := term.CursorAtPrompt()
	if err != nil {
		t.Fatal(err)
	}
	if atPrompt {
		t.Fatal("expected a fresh terminal not to be at a semantic prompt")
	}

	term.VTWrite([]byte("\x1b]133;A\x07"))
	atPrompt, err = term.CursorAtPrompt()
	if err != nil {
		t.Fatal(err)
	}
	if !atPrompt {
		t.Fatal("expected OSC 133 prompt start to mark the cursor at a prompt")
	}

	term.VTWrite([]byte("\x1b[?1049h"))
	atPrompt, err = term.CursorAtPrompt()
	if err != nil {
		t.Fatal(err)
	}
	if atPrompt {
		t.Fatal("expected alternate screen to suppress semantic prompt state")
	}
}

func TestTerminalColorRoundTrip(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// No color set initially.
	fg, err := term.ColorForeground()
	if err != nil {
		t.Fatal(err)
	}
	if fg != nil {
		t.Fatal("expected nil foreground before setting")
	}

	// Set and read back.
	red := &ColorRGB{R: 255, G: 0, B: 0}
	if err := term.SetColorForeground(red); err != nil {
		t.Fatal(err)
	}
	fg, err = term.ColorForeground()
	if err != nil {
		t.Fatal(err)
	}
	if fg == nil || *fg != *red {
		t.Fatalf("expected %+v, got %+v", red, fg)
	}

	// Default getter should also return the value.
	fgDef, err := term.ColorForegroundDefault()
	if err != nil {
		t.Fatal(err)
	}
	if fgDef == nil || *fgDef != *red {
		t.Fatalf("expected default %+v, got %+v", red, fgDef)
	}

	// Clear and verify nil again.
	if err := term.SetColorForeground(nil); err != nil {
		t.Fatal(err)
	}
	fg, _ = term.ColorForeground()
	if fg != nil {
		t.Fatal("expected nil foreground after clearing")
	}
}

func TestTerminalPaletteRoundTrip(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// Read default palette.
	p, err := term.ColorPalette()
	if err != nil {
		t.Fatal(err)
	}
	if p == nil {
		t.Fatal("expected non-nil palette")
	}

	// Set a custom palette and read it back.
	var custom Palette
	for i := range custom {
		custom[i] = ColorRGB{R: uint8(i), G: 0, B: 0}
	}
	if err := term.SetColorPalette(&custom); err != nil {
		t.Fatal(err)
	}
	p, _ = term.ColorPalette()
	if p[0] != (ColorRGB{R: 0, G: 0, B: 0}) {
		t.Fatalf("expected palette[0] = {0,0,0}, got %+v", p[0])
	}
	if p[128] != (ColorRGB{R: 128, G: 0, B: 0}) {
		t.Fatalf("expected palette[128] = {128,0,0}, got %+v", p[128])
	}
}

func TestTerminalMouseShape(t *testing.T) {
	term, err := NewTerminal(WithSize(10, 3))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	for _, tc := range []struct {
		input string
		want  MouseShape
	}{
		{"", MouseShapeText},
		{"\x1b]22;pointer\a", MouseShapePointer},
		{"\x1b]22;crosshair\x1b\\", MouseShapeCrosshair},
		{"\x1b]22;not-a-shape\a", MouseShapeCrosshair},
		// Reset preserves the application-requested shape.
		{"\x1bc", MouseShapeCrosshair},
	} {
		term.VTWrite([]byte(tc.input))
		if got, err := term.MouseShape(); err != nil || got != tc.want {
			t.Fatalf("%q: got %v, %v; want %v", tc.input, got, err, tc.want)
		}
	}
}

func TestTerminalMemoryUsage(t *testing.T) {
	term, err := NewTerminal(WithSize(80, 24), WithMaxScrollbackLines(100000))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	usage, err := term.MemoryUsage()
	if err != nil {
		t.Fatal(err)
	}
	if usage.Primary.Pages == 0 {
		t.Fatal("expected primary screen to have pages")
	}
	if usage.Primary.ResidentBytes == 0 {
		t.Fatal("expected primary screen to have resident bytes")
	}
	if usage.Primary.VirtualBytes < usage.Primary.ResidentBytes {
		t.Fatalf("expected virtual bytes %d >= resident bytes %d",
			usage.Primary.VirtualBytes, usage.Primary.ResidentBytes)
	}
	if usage.Alternate != (ScreenMemoryUsage{}) {
		t.Fatalf("expected empty alternate screen usage, got %+v", usage.Alternate)
	}

	// Switching to the alternate screen allocates its pages.
	term.VTWrite([]byte("\x1b[?1049h"))
	usage, err = term.MemoryUsage()
	if err != nil {
		t.Fatal(err)
	}
	if usage.Alternate.Pages == 0 {
		t.Fatal("expected alternate screen to have pages")
	}
	total := usage.Total()
	if total.Pages != usage.Primary.Pages+usage.Alternate.Pages {
		t.Fatalf("unexpected total pages %d", total.Pages)
	}
	if total.ResidentBytes != usage.Primary.ResidentBytes+usage.Alternate.ResidentBytes {
		t.Fatalf("unexpected total resident bytes %d", total.ResidentBytes)
	}
	term.VTWrite([]byte("\x1b[?1049l"))

	// Fill enough scrollback to span many pages, then compress it.
	line := []byte(strings.Repeat("x", 79) + "\r\n")
	for range 20000 {
		term.VTWrite(line)
	}
	before, err := term.MemoryUsage()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Compress(TerminalCompressionFull); err != nil {
		t.Fatal(err)
	}
	after, err := term.MemoryUsage()
	if err != nil {
		t.Fatal(err)
	}
	if !after.CompressionSupported {
		if after.Primary.CompressedPages != 0 || after.Primary.CompressedBytes != 0 {
			t.Fatalf("expected no compressed pages when unsupported, got %+v", after.Primary)
		}
		return
	}
	if after.Primary.CompressedPages == 0 {
		t.Fatal("expected compressed pages after full compression")
	}
	if after.Primary.CompressedBytes == 0 {
		t.Fatal("expected compressed bytes after full compression")
	}
	if after.Primary.ResidentBytes >= before.Primary.ResidentBytes {
		t.Fatalf("expected resident bytes to drop: before %d, after %d",
			before.Primary.ResidentBytes, after.Primary.ResidentBytes)
	}
}

// TestTerminalModifyOtherKeysState2 checks that the getter follows each
// sequence that changes xterm's modifyOtherKeys state 2. Every case starts
// with the state on, writes one input, and checks the result.
func TestTerminalModifyOtherKeysState2(t *testing.T) {
	term, err := NewTerminal(WithSize(10, 3))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// A new terminal starts with the state off.
	if on, err := term.ModifyOtherKeysState2(); err != nil || on {
		t.Fatalf("new terminal: got %v, %v; want false", on, err)
	}

	const enable = "\x1b[>4;2m"
	for _, tc := range []struct {
		name  string
		input string
		want  bool
	}{
		// Turns off.
		{"modifyOtherKeys 0", "\x1b[>4;0m", false},
		{"modifyOtherKeys 1", "\x1b[>4;1m", false},
		{"modifyOtherKeys 3", "\x1b[>4;3m", false},
		{"modifyOtherKeys no value", "\x1b[>4m", false},
		{"reset all key modifiers", "\x1b[>m", false},
		{"modifyKeyboard", "\x1b[>0m", false},
		{"modifyCursorKeys with value", "\x1b[>1;2m", false},
		{"modifyFunctionKeys", "\x1b[>2m", false},
		{"disable modifiers", "\x1b[>4n", false},
		{"disable modifiers no value", "\x1b[>n", false},
		{"DECSTR", "\x1b[!p", false},
		{"RIS", "\x1bc", false},

		// Leaves it alone.
		{"enable again", enable, true},
		{"modifyKeypadKeys", "\x1b[>3m", true},
		{"modifyStringKeys", "\x1b[>5m", true},
		{"three parameters", "\x1b[>4;1;0m", true},
		{"alternate screen", "\x1b[?1049h", true},
		{"primary screen", "\x1b[?1049l", true},
	} {
		term.VTWrite([]byte(enable))
		if on, err := term.ModifyOtherKeysState2(); err != nil || !on {
			t.Fatalf("%s: after %q got %v, %v; want true", tc.name, enable, on, err)
		}
		term.VTWrite([]byte(tc.input))
		if on, err := term.ModifyOtherKeysState2(); err != nil || on != tc.want {
			t.Fatalf("%s: after %q got %v, %v; want %v", tc.name, tc.input, on, err, tc.want)
		}
	}

	// Terminal.Reset clears it too.
	term.VTWrite([]byte(enable))
	term.Reset()
	if on, err := term.ModifyOtherKeysState2(); err != nil || on {
		t.Fatalf("after Reset: got %v, %v; want false", on, err)
	}

	// GetMulti reads the same value.
	term.VTWrite([]byte(enable))
	var v bool
	if err := term.GetMulti(
		[]TerminalData{TerminalDataModifyOtherKeysState2},
		[]unsafe.Pointer{unsafe.Pointer(&v)},
	); err != nil || !v {
		t.Fatalf("GetMulti: got %v, %v; want true", v, err)
	}
}

// TestTerminalModifyOtherKeysState2Snapshot checks that a restored
// terminal has the state that was saved.
func TestTerminalModifyOtherKeysState2Snapshot(t *testing.T) {
	for _, want := range []bool{false, true} {
		term, err := NewTerminal(WithSize(10, 3))
		if err != nil {
			t.Fatal(err)
		}
		if want {
			term.VTWrite([]byte("\x1b[>4;2m"))
		}
		data, err := term.Snapshot()
		term.Close()
		if err != nil {
			t.Fatal(err)
		}

		decoder, err := NewSnapshotDecoderBytesCopy(data)
		if err != nil {
			t.Fatal(err)
		}
		restored, err := decoder.Decode()
		decoder.Close()
		if err != nil {
			t.Fatal(err)
		}
		on, err := restored.ModifyOtherKeysState2()
		restored.Close()
		if err != nil || on != want {
			t.Fatalf("restored: got %v, %v; want %v", on, err, want)
		}
	}
}

// TestTerminalMouseShiftCapture checks the XTSHIFTESCAPE getter, which
// reports ok=false until the program sets a value.
func TestTerminalMouseShiftCapture(t *testing.T) {
	term, err := NewTerminal(WithSize(10, 3))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	if _, ok, err := term.MouseShiftCapture(); err != nil || ok {
		t.Fatalf("new terminal: got ok=%v, %v; want ok=false", ok, err)
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"\x1b[>1s", true},
		{"\x1b[>0s", false},
	} {
		term.VTWrite([]byte(tc.input))
		capture, ok, err := term.MouseShiftCapture()
		if err != nil || !ok || capture != tc.want {
			t.Fatalf("%q: got %v, ok=%v, %v; want %v", tc.input, capture, ok, err, tc.want)
		}
	}
}
