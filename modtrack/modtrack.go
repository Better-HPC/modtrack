package main

import (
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
	logStatus(err, "Using Lmod executable : %s", lmodPath)

	// Fetch Lmod version
	lmodVersion, err := getLmodVersion(lmodPath)
	logStatus(err, "Found Lmod version : %s", lmodVersion)

	// Fetch Lmod packages

	if args.Spack {
		// Fetch Spack metadata
		// Merge Spack metadata with Lmod inventory
	}

	// Generate SBOM
}
