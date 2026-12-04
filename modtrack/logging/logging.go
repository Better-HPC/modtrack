// Package logging provides status and error reporting for command-line output.
//
// Messages are written to stderr so they never mix with data written to stdout.
// Success messages are shown only in verbose mode, while errors are always shown
// and terminate the process. Call [Setup] once at startup, then report each
// step's outcome with [DisplaySuccess] or [DisplayFailure].
package logging

import (
	"io"
	"os"

	"github.com/pterm/pterm"
	"golang.org/x/term"
)

var (
	// success prints success messages to stderr with a green check prefix.
	success = pterm.PrefixPrinter{
		Prefix: pterm.Prefix{Text: "✓", Style: pterm.NewStyle(pterm.FgGreen)},
		Writer: os.Stderr,
	}

	// failure prints error messages to stderr with a red "error:" prefix.
	failure = pterm.PrefixPrinter{
		Prefix: pterm.Prefix{Text: "error:", Style: pterm.NewStyle(pterm.FgRed)},
		Writer: os.Stderr,
	}
)

// Setup configures logging output.
//
// Success messages are discarded unless verbose is set. Styling is disabled when
// stderr is not a terminal or the NO_COLOR environment variable is set.
func Setup(verbose bool) {
	if !verbose {
		success.Writer = io.Discard
	}

	// Disable color output when piped, redirected, or NO_COLOR is set
	if !term.IsTerminal(int(os.Stderr.Fd())) || os.Getenv("NO_COLOR") != "" {
		pterm.DisableStyling()
	}
}

// DisplaySuccess prints a formatted success message to the CLI
func DisplaySuccess(format string, args ...any) {
	success.Printfln(format, args...)
}

// DisplayFailure prints a formatted failure message to the CLI
func DisplayFailure(err error) {
	pterm.Fprintln(os.Stderr)
	failure.Println(err)
}
