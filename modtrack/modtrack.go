package main

import (
	"fmt"
	"os"
)

const ErrorExitCode = 1
const SuccessExitCode = 0

func exitOnError(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(ErrorExitCode)
	}
}

func main() {
	// Automatically exits on --help and --version flags
	args, err := parse(os.Args[1:])
	exitOnError(err)

	fmt.Printf("Parsed CLI arguments:\n")
	fmt.Printf("  Version:    %t\n", args.Version)
	fmt.Printf("  Stdout:     %t\n", args.Stdout)
	fmt.Printf("  Output:     %s\n", args.Output)
	fmt.Printf("  ModulePath: %s\n", args.ModulePath)
	fmt.Printf("  Spack:      %t\n", args.Spack)

	os.Exit(SuccessExitCode)
}
