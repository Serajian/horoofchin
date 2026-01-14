package logger

import (
	"fmt"
)

// ANSI codes
const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	cyan    = "\033[36m"
	magenta = "\033[35m"
)

const separator = "<-------------------->"

// Yellow log message with yellow color
func Yellow(format interface{}, args ...interface{}) {
	colorLog(yellow+bold, green, format, args...)
}

// Red log message with red color
func Red(format interface{}, args ...interface{}) {
	colorLog(red+bold, cyan, format, args...)
}

// Blue log message with blue color
func Blue(format interface{}, args ...interface{}) {
	colorLog(blue+bold, red, format, args...)
}

func Green(format interface{}, args ...interface{}) {
	colorLog(green+bold, green, format, args...)
}

func colorLog(colorMsg, colorPath, format interface{}, args ...interface{}) {
	var msg string

	switch f := format.(type) {
	case string:
		msg = fmt.Sprintf(f, args...)
	default:
		msg = fmt.Sprint(append([]interface{}{f}, args...)...)
	}

	fmt.Printf("%s%s%s\n", colorMsg, msg, reset)

}
