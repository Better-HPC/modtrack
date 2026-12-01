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
	logging.LogStatusOrExit(err, "Found Lmod executable: %s", lmodPath)

	// Locate Lmod `spider` executable
	spiderPath, err := lmod.FindSpider()
	logging.LogStatusOrExit(err, "Found spider executable: %s", spiderPath)

	// Fetch Lmod version
	lmodVersion, err := lmod.GetLmodVersion(lmodPath)
	logging.LogStatusOrExit(err, "Using Lmod version: %s", lmodVersion)

	// Fetch Lmod packages
	spiderData, err := lmod.GetLmodPackages(spiderPath, args.ModulePath)
	logging.LogStatusOrExit(err, "Found %d unique module names", len(spiderData))

	// Convert Lmod packages into the standard inventory format
	inventory, err := lmod.ParseLmodInventory(spiderData, lmodVersion)
	logging.LogStatusOrExit(err, "Parsed %d modulefiles", len(inventory.Packages))

	if args.Spack {
		// TODO: Fetch Spack metadata
		// TODO: Update Lmod inventory with Spack metadata
		logging.LogStatusOrExit(errors.New("Spack is not yet supported"), "")
	}

	// Resolve CPEs for each package, in order of precedence
	// TODO: Load the CPE/PURL mapping file
	// TODO: Use CPEs/PURLs declared in modulefiles via whatis("CPE: ...")
	// TODO: Derive CPEs/PURLs for packages that are still unresolved
	// TODO: Mark packages without a CPE as unresolved

	// TODO: Generate the CycloneDX SBOM
	// TODO: Write the CycloneDX to disk or STDOUT
}
