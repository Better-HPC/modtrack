package main

import (
	"errors"
	"os"
)

func main() {
	parser := createParser()

	// Parse CLI options
	args, err := parseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)
	setupLogging(args.Verbose)

	// Locate Lmod
	lmodPath, err := findLmod()
	logStatusOrExit(err, "Using Lmod executable : %s", lmodPath)

	// Locate Lmod spider
	spiderPath, err := findSpider()
	logStatusOrExit(err, "Using Lmod spider : %s", spiderPath)

	// Fetch Lmod version
	lmodVersion, err := getLmodVersion(lmodPath)
	logStatusOrExit(err, "Found Lmod version : %s", lmodVersion)

	// TODO: Fetch Lmod packages

	if args.Spack {
		// TODO: Fetch Spack metadata
		// TODO: Merge Spack metadata with Lmod inventory
		logStatusOrExit(errors.New("Spack is not yet supported"), "")
	}

	// TODO: Generate SBOM
}
