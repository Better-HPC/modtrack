package logging

import (
	"io"
	"os"

	"github.com/pterm/pterm"
	"golang.org/x/term"
)

var (
	success = pterm.PrefixPrinter{
		Prefix: pterm.Prefix{Text: "✓", Style: pterm.NewStyle(pterm.FgGreen)},
		Writer: os.Stderr,
	}
	failure = pterm.PrefixPrinter{
		Prefix: pterm.Prefix{Text: "error:", Style: pterm.NewStyle(pterm.FgRed)},
		Writer: os.Stderr,
	}
)

func SetupLogging(verbose bool) {
	if !verbose {
		success.Writer = io.Discard
	}

	// Disable color output when piped, redirected, or NO_COLOR is set
	if !term.IsTerminal(int(os.Stderr.Fd())) || os.Getenv("NO_COLOR") != "" {
		pterm.DisableStyling()
	}
}

func LogStatusOrExit(err error, format string, v ...any) {
	if err != nil {
		pterm.Fprintln(os.Stderr)
		failure.Println(err)
		os.Exit(1)
	}

	success.Printfln(format, v...)
}
