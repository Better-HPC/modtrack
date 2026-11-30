package main

import (
	"errors"

	"github.com/alecthomas/kong"
)

const name = "modtrack"
const description = "Generate SBOMs for HPC Lmod environments."
const version = "0.0.0"

type CLI struct {
	// General options
	Version kong.VersionFlag `help:"Display the application version."`
	Verbose bool             `help:"Display status messages using STDERR."`

	// Discovery options
	ModulePath []string `help:"Lmod module path(s) to scan." sep:":" env:"MODULEPATH" group:"Discovery"`
	Spack      bool     `help:"Enable Spack metadata discovery." group:"Discovery"`

	// SBOM output options
	Stdout bool   `help:"Write the SBOM to stdout." group:"Output"`
	Output string `help:"Write the SBOM to a file." type:"path" group:"Output"`
}

func (cli *CLI) Validate() error {
	if !cli.Stdout && cli.Output == "" {
		return errors.New("at least one output destination is required; specify --stdout or --output")
	}

	return nil
}

func createParser() *kong.Kong {
	var cli CLI
	return kong.Must(&cli,
		kong.Name(name),
		kong.Description(description),
		kong.UsageOnError(),
		kong.Vars{"version": version})
}

func parseArgs(parser *kong.Kong, args []string) (CLI, error) {
	_, err := parser.Parse(args)
	return parser.Model.Target.Interface().(CLI), err
}
