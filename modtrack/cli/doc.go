// Package cli is responsible for handling input/output from the terminal.
//
// Argument parsing converts command line inputs into a validated [Options]
// object. Call [CreateParser] to build a parser, then pass it to [ParseArgs]
// to parse CLI arguments.
//
// Status reporting writes to stderr so messages never mix with SBOM data written
// to stdout. Call [ConfigureOutput] once at startup to set the output verbosity.
// Application status messages are written to the terminal using [ReportSuccess]
// or [ReportFailure] depending on the status message.
package cli
