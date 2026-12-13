package cli

import (
	"io"
	"os"

	"github.com/pterm/pterm"
	"golang.org/x/term"
)

// The default output stream for all application messages
var outputStream = os.Stderr

// success prints success messages to stderr with a green check prefix.
var success = pterm.PrefixPrinter{
	Prefix: pterm.Prefix{Text: "✓", Style: pterm.NewStyle(pterm.FgGreen)},
	Writer: outputStream,
}

// failure prints error messages to stderr with a red "error:" prefix.
var failure = pterm.PrefixPrinter{
	Prefix: pterm.Prefix{Text: "error:", Style: pterm.NewStyle(pterm.FgRed)},
	Writer: outputStream,
}

// ConfigureOutput configures logging output.
//
// Success messages are discarded unless verbose is set. Styling is disabled when
// stderr is not a terminal or the NO_COLOR environment variable is set.
func ConfigureOutput(verbose bool) {
	if verbose {
		success.Writer = outputStream
	} else {
		success.Writer = io.Discard
	}

	// Disable color output when piped, redirected, or NO_COLOR is set
	if !term.IsTerminal(int(os.Stderr.Fd())) || os.Getenv("NO_COLOR") != "" {
		pterm.DisableStyling()
	}
}

// ReportSuccess prints a formatted success message to the CLI.
func ReportSuccess(format string, args ...any) {
	success.Printfln(format, args...)
}

// ReportFailure prints a formatted failure message to the CLI.
func ReportFailure(err error) {
	pterm.Fprintln(os.Stderr)
	failure.Println(err)
}
