package logger

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// capture swaps the package writer for the duration of fn and returns what was
// written, with ANSI escape sequences stripped.
func capture(t *testing.T, fn func()) string {
	t.Helper()
	var buf bytes.Buffer
	prev := out
	out = &buf
	defer func() { out = prev }()
	fn()
	return stripANSI(buf.String())
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\033' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func TestLiteralPercentIsNotTreatedAsVerb(t *testing.T) {
	tests := []struct{ in, want string }{
		{"a%bc", "a%bc\n"},
		{"100% sure", "100% sure\n"},
		{"%d", "%d\n"},
		{"سلام", "سلام\n"},
	}
	for _, tt := range tests {
		if got := capture(t, func() { Green(tt.in) }); got != tt.want {
			t.Errorf("Green(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFormattingStillWorksWithArgs(t *testing.T) {
	got := capture(t, func() { Blue("%d of %d", 3, 7) })
	if got != "3 of 7\n" {
		t.Errorf("got %q, want %q", got, "3 of 7\n")
	}
}

func TestNonStringValues(t *testing.T) {
	if got := capture(t, func() { Blue(42) }); got != "42\n" {
		t.Errorf("Blue(42) = %q, want %q", got, "42\n")
	}
	if got := capture(t, func() { Red(errors.New("boom")) }); got != "boom\n" {
		t.Errorf("Red(err) = %q, want %q", got, "boom\n")
	}
}

func TestEachColorEmitsItsCode(t *testing.T) {
	var buf bytes.Buffer
	prev := out
	out = &buf
	defer func() { out = prev }()

	for _, tc := range []struct {
		fn   func(any, ...any)
		code string
	}{{Red, red}, {Green, green}, {Blue, blue}, {Yellow, yellow}} {
		buf.Reset()
		tc.fn("x")
		if !strings.Contains(buf.String(), tc.code) {
			t.Errorf("output %q missing color code %q", buf.String(), tc.code)
		}
		if !strings.HasSuffix(buf.String(), reset+"\n") {
			t.Errorf("output %q does not reset color", buf.String())
		}
	}
}
