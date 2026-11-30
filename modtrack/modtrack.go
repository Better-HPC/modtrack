package main

import (
	"fmt"
	"os"
)

func main() {
	parser := createParser()

	// Parse CLI options
	args, err := parseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)

	// Locate Lmod
	lmodPath, err := findLmod()
	parser.FatalIfErrorf(err)
	if args.Verbose {
		fmt.Fprintf(os.Stderr, "Using Lmod executable : %s\n", lmodPath)
	}

	// Fetch Lmod version

	// Fetch Lmod packages

	if args.Spack {
		// Fetch Spack metadata
		// Merge Spack metadata with Lmod inventory
	}

	// Generate SBOM
}
