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
	logging.Setup(args.Verbose)

	// TODO: Drop this once spack support is added
	if args.Spack {
		logging.DisplayStatusOrExit(errors.New("Spack is not yet supported"), "")
	}

	// Locate the `module` executable
	moduleExec, err := lmod.FindModule(args.LmodCmd)
	logging.DisplayStatusOrExit(err, "Found module executable: %s", moduleExec)

	// Fetch the `module` version
	moduleVersion, err := lmod.FetchModuleVersion(moduleExec)
	logging.DisplayStatusOrExit(err, "Using module version: %s", moduleVersion)

	// Locate the `spider` executable
	spiderExec, err := lmod.FindSpider(args.LmodDir)
	logging.DisplayStatusOrExit(err, "Found spider executable: %s", spiderExec)

	// Fetch the `spider` version
	spiderVersion, err := lmod.FetchSpiderVersion(spiderExec)
	logging.DisplayStatusOrExit(err, "Using spider version: %s", spiderVersion)

	// Initialize an empty inventory and record its provenance
	inventory := models.NewInventory()
	inventory.AddTool(cli.Name, cli.Version)
	inventory.SetMetadataProperty("lmod-version", moduleVersion)
	inventory.SetMetadataProperty("module-path", strings.Join(args.ModulePath, ":"))

	// Fetch package data with `spider`
	spiderData, err := lmod.FetchSpiderData(spiderExec, args.ModulePath)
	logging.DisplayStatusOrExit(err, "Found %d unique module names", len(spiderData))

	// Populate the inventory with the `spider` data
	err = lmod.ParseInventory(inventory, spiderData, moduleVersion)
	logging.DisplayStatusOrExit(err, "Parsed %d modulefiles", len(inventory.Components))

	if args.Spack {
		// TODO: Fetch Spack metadata
		// TODO: Update Lmod inventory with Spack metadata
	}

	// Resolve CPEs for each package, in order of precedence
	// TODO: Derive CPEs/PURLs for packages that are still unresolved
	// TODO: Mark packages without a CPE as unresolved

	// Validate the inventory
	err = inventory.Validate()
	logging.DisplayStatusOrExit(err, "Validated inventory")

	// Generate the CycloneDX SBOM and write to disk or STDOUT
	bom := sbom.Build(inventory)
	err = sbom.Write(bom, args.Stdout, args.Output)
	logging.DisplayStatusOrExit(err, "Wrote SBOM with %d components", len(inventory.Components))
}
