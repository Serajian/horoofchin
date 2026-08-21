// Package logger prints colored messages to the terminal.
package logger

import (
	"fmt"
	"io"
	"os"
)

// ANSI codes
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
)

// out is where messages go. Swapped in tests.
var out io.Writer = os.Stdout

// Yellow logs a message in yellow.
func Yellow(format any, args ...any) { colorLog(yellow+bold, format, args...) }

// Red logs a message in red.
func Red(format any, args ...any) { colorLog(red+bold, format, args...) }

// Blue logs a message in blue.
func Blue(format any, args ...any) { colorLog(blue+bold, format, args...) }

// Green logs a message in green.
func Green(format any, args ...any) { colorLog(green+bold, format, args...) }

func colorLog(color string, format any, args ...any) {
	var msg string

	switch f := format.(type) {
	case string:
		// Only treat the string as a format when there is something to
		// substitute; otherwise a literal "%" would come out as "%!x(MISSING)".
		if len(args) == 0 {
			msg = f
		} else {
			msg = fmt.Sprintf(f, args...)
		}
	default:
		msg = fmt.Sprint(append([]any{f}, args...)...)
	}

	fmt.Fprintf(out, "%s%s%s\n", color, msg, reset)
}

// SetOutput redirects log output. Passing nil restores os.Stdout.
func SetOutput(w io.Writer) {
	if w == nil {
		w = os.Stdout
	}
	out = w
}
