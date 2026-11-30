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

	fmt.Printf("Parsed CLI arguments:\n")
	fmt.Printf("  Stdout:     %t\n", args.Stdout)
	fmt.Printf("  Output:     %s\n", args.Output)
	fmt.Printf("  ModulePath: %s\n", args.ModulePath)
	fmt.Printf("  Spack:      %t\n", args.Spack)
}
