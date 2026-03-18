// Package log is an opinionated logging utility that provides a simple
// interface for logging at different levels (DEBUG, INFO, WARNING, ERROR).
//
// It allows to set the log level and output destination, and provides convenience functions
// for logging messages with file and line number information.
// The default log level is INFO, and the default output is os.Stderr. You can change
// these settings using SetLevel and SetOutput functions.
// Example usage:
//
//	import "forum/log"
//
//	log.SetLevel(log.DEBUG)
//	log.SetOutput(os.Stdout)
//
//	log.Debug("This is a debug message")
//	log.Info("This is an info message")
//	log.Warning("This is a warning message")
//	log.Error("This is an error message")
package log

import (
	"io"
	"log"
	"os"
)

// Level of logging by severity.
const (
	DEBUG = iota
	INFO
	WARNING
	ERROR
)

var (
	// Default log level and output
	level            = INFO
	output io.Writer = os.Stderr

	// Loggers for each level
	DebugLog   = log.New(io.Discard, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
	InfoLog    = log.New(output, "INFO:  ", log.Ldate|log.Ltime|log.Lshortfile)
	WarningLog = log.New(output, "WARNING: ", log.Ldate|log.Ltime|log.Lshortfile)
	ErrorLog   = log.New(output, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	// Convenience functions for logging at each level
	Debug   = DebugLog.Println
	Info    = InfoLog.Println
	Warning = WarningLog.Println
	Error   = ErrorLog.Println

	Debugf   = DebugLog.Printf
	Infof    = InfoLog.Printf
	Warningf = WarningLog.Printf
	Errorf   = ErrorLog.Printf

	Fatal  = ErrorLog.Fatal
	Fatalf = ErrorLog.Fatalf
)

func SetLevel(l int) {
	level = l
	SetOutput(output) // Update loggers with new output
}

func SetOutput(w io.Writer) {
	output = w
	DebugLog.SetOutput(io.Discard)
	InfoLog.SetOutput(io.Discard)
	WarningLog.SetOutput(io.Discard)
	ErrorLog.SetOutput(io.Discard)

	switch level {
	case DEBUG:
		DebugLog.SetOutput(output)
		InfoLog.SetOutput(output)
		WarningLog.SetOutput(output)
		ErrorLog.SetOutput(output)
	case INFO:
		InfoLog.SetOutput(output)
		WarningLog.SetOutput(output)
		ErrorLog.SetOutput(output)
	case WARNING:
		WarningLog.SetOutput(output)
		ErrorLog.SetOutput(output)
	case ERROR:
		ErrorLog.SetOutput(output)
	default:
		InfoLog.SetOutput(output)
		WarningLog.SetOutput(output)
		ErrorLog.SetOutput(output)
	}
}

func Level() int {
	return level
}

func Output() io.Writer {
	return output
}
