package logging

import (
	"io"
	"log"
	"os"
)

var statusLogger = log.New(io.Discard, "  ", 0)
var errorLogger = log.New(os.Stderr, "\nerror: ", 0)

func SetupLogging(verbose bool) {
	if verbose {
		statusLogger.SetOutput(os.Stderr)
	}
}

func LogStatusOrExit(err error, format string, v ...any) {
	if err != nil {
		errorLogger.Fatal(err)
	}

	statusLogger.Printf(format, v...)
}
