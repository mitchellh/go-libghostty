package libghostty

import "testing"

func TestModeValueANSI(t *testing.T) {
	m := ModeInsert
	if m.Value() != 4 {
		t.Fatalf("expected value 4, got %d", m.Value())
	}
	if !m.ANSI() {
		t.Fatal("expected ANSI mode")
	}
}

func TestModeValueDEC(t *testing.T) {
	m := ModeCursorVisible
	if m.Value() != 25 {
		t.Fatalf("expected value 25, got %d", m.Value())
	}
	if m.ANSI() {
		t.Fatal("expected DEC private mode")
	}
}

func TestModeVisibilityReport(t *testing.T) {
	if got := ModeReportVisibility.Value(); got != 2033 {
		t.Fatalf("expected value 2033, got %d", got)
	}
	if ModeReportVisibility.ANSI() {
		t.Fatal("expected DEC private mode")
	}
}

func TestModePasteEvents(t *testing.T) {
	if got := ModeKittyPasteEvents.Value(); got != 5522 {
		t.Fatalf("expected value 5522, got %d", got)
	}
	if ModeKittyPasteEvents.ANSI() {
		t.Fatal("expected DEC private mode")
	}
}

func TestNewModeAndReportEncode(t *testing.T) {
	mode := NewMode(25, false)
	if mode != ModeCursorVisible {
		t.Fatalf("expected cursor-visible mode, got %d", mode)
	}

	report, err := ModeReportEncode(mode, ModeReportSet)
	if err != nil {
		t.Fatal(err)
	}
	if want := "\x1b[?25;1$y"; string(report) != want {
		t.Fatalf("expected %q, got %q", want, report)
	}
}

// TestModeWin32Input checks that mode 9001 is a DEC private mode, and
// that the terminal records it when a program turns it on and off.
func TestModeWin32Input(t *testing.T) {
	if got := ModeWin32Input.Value(); got != 9001 {
		t.Fatalf("expected value 9001, got %d", got)
	}
	if ModeWin32Input.ANSI() {
		t.Fatal("expected DEC private mode")
	}

	term, err := NewTerminal(WithSize(80, 24))
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()

	// Off by default.
	if on, err := term.Mode(ModeWin32Input); err != nil {
		t.Fatal(err)
	} else if on {
		t.Fatal("expected mode 9001 to be off by default")
	}

	// A Windows console host writes this when it starts.
	term.VTWrite([]byte("\x1b[?9001h"))
	if on, err := term.Mode(ModeWin32Input); err != nil {
		t.Fatal(err)
	} else if !on {
		t.Fatal("expected mode 9001 to be on after CSI ? 9001 h")
	}

	term.VTWrite([]byte("\x1b[?9001l"))
	if on, err := term.Mode(ModeWin32Input); err != nil {
		t.Fatal(err)
	} else if on {
		t.Fatal("expected mode 9001 to be off after CSI ? 9001 l")
	}
}
