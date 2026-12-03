package main

import (
	"errors"
	"os"
	"strings"

	"github.com/Better-HPC/modtrack/cli"
	"github.com/Better-HPC/modtrack/lmod"
	"github.com/Better-HPC/modtrack/logging"
	"github.com/Better-HPC/modtrack/models"
	"github.com/Better-HPC/modtrack/sbom"
)

// TODO: Add contexts to manage early termination and timeouts
func main() {
	parser := cli.CreateParser()

	// Parse CLI options
	args, err := cli.ParseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)
	logging.SetupLogging(args.Verbose)

	// TODO: Drop this once spack support is added
	if args.Spack {
		logging.LogStatusOrExit(errors.New("Spack is not yet supported"), "")
	}

	// Locate Lmod `module` executable
	lmodPath, err := lmod.FindLmod()
	logging.LogStatusOrExit(err, "Found Lmod executable: %s", lmodPath)

	// Fetch Lmod version
	lmodVersion, err := lmod.GetLmodVersion(lmodPath)
	logging.LogStatusOrExit(err, "Using Lmod version: %s", lmodVersion)

	// Locate Lmod `spider` executable
	spiderPath, err := lmod.FindSpider()
	logging.LogStatusOrExit(err, "Found spider executable: %s", spiderPath)

	// Fetch spider version
	spiderVersion, err := lmod.GetSpiderVersion(spiderPath)
	logging.LogStatusOrExit(err, "Using spider version: %s", spiderVersion)

	// Initialize an empty inventory and record its provenance
	inventory := models.NewInventory()
	inventory.AddTool(cli.Name, cli.Version)
	inventory.SetMetadataProperty("lmod-version", lmodVersion)
	inventory.SetMetadataProperty("module-path", strings.Join(args.ModulePath, ":"))

	// Fetch Lmod packages
	spiderData, err := lmod.GetLmodPackages(spiderPath, args.ModulePath)
	logging.LogStatusOrExit(err, "Found %d unique module names", len(spiderData))

	// Populate the inventory with the Lmod packages
	err = lmod.ParseLmodInventory(inventory, spiderData, lmodVersion)
	logging.LogStatusOrExit(err, "Parsed %d modulefiles", len(inventory.Components))

	if args.Spack {
		// TODO: Fetch Spack metadata
		// TODO: Update Lmod inventory with Spack metadata
	}

	// Resolve CPEs for each package, in order of precedence
	// TODO: Derive CPEs/PURLs for packages that are still unresolved
	// TODO: Mark packages without a CPE as unresolved

	// Validate the inventory
	err = inventory.Validate()
	logging.LogStatusOrExit(err, "Validated inventory")

	// Generate the CycloneDX SBOM and write to disk or STDOUT
	bom := sbom.Build(inventory)
	err = sbom.Write(bom, args.Stdout, args.Output)
	logging.LogStatusOrExit(err, "Wrote SBOM with %d components", len(inventory.Components))
}
