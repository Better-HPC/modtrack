package main

import (
	"errors"
	"os"

	"github.com/Better-HPC/modtrack/cli"
	"github.com/Better-HPC/modtrack/lmod"
	"github.com/Better-HPC/modtrack/logging"
)

func main() {
	parser := cli.CreateParser()

	// Parse CLI options
	args, err := cli.ParseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)
	logging.SetupLogging(args.Verbose)

	// Locate Lmod `module` executable
	lmodPath, err := lmod.FindLmod()
	logging.LogStatusOrExit(err, "Using Lmod executable: %s", lmodPath)

	// Locate Lmod `spider` executable
	spiderPath, err := lmod.FindSpider()
	logging.LogStatusOrExit(err, "Using spider executable: %s", spiderPath)

	// Fetch Lmod version
	lmodVersion, err := lmod.GetLmodVersion(lmodPath)
	logging.LogStatusOrExit(err, "Found Lmod version: %s", lmodVersion)

	// TODO: Fetch Lmod packages

	if args.Spack {
		// TODO: Fetch Spack metadata
		// TODO: Merge Spack metadata with Lmod inventory
		logging.LogStatusOrExit(errors.New("Spack is not yet supported"), "")
	}

	// TODO: Generate SBOM
}
