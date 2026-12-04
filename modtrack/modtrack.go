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

func main() {
	// Parse CLI options
	parser := cli.CreateParser()
	args, err := cli.ParseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)

	// Initialize and execute the application
	logging.Setup(args.Verbose)
	code, err := run(args)
	if err != nil {
		logging.DisplayFailure(err)
	}

	// Propagate the application exit code
	os.Exit(code)
}

// run executes modtrack with the given CLI arguments and returns the process exit status.
// TODO: Add contexts to manage early termination and timeouts
func run(args cli.Options) (int, error) {
	// TODO: Drop this once spack support is added
	if args.Spack {
		return 1, errors.New("Spack is not yet supported")
	}

	// Locate the `module` executable
	moduleExec, err := lmod.FindModule(args.LmodCmd)
	if err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Found module executable: %s", moduleExec)

	// Fetch the `module` version
	moduleVersion, err := lmod.FetchModuleVersion(moduleExec)
	if err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Using module version: %s", moduleVersion)

	// Locate the `spider` executable
	spiderExec, err := lmod.FindSpider(args.LmodDir)
	if err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Found spider executable: %s", spiderExec)

	// Fetch the `spider` version
	spiderVersion, err := lmod.FetchSpiderVersion(spiderExec)
	if err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Using spider version: %s", spiderVersion)

	// Initialize an empty inventory and record its provenance
	// TODO: add explicit build step function
	inventory := models.NewInventory()
	inventory.AddTool(cli.Name, cli.Version)
	inventory.SetMetadataProperty("lmod-version", moduleVersion)
	inventory.SetMetadataProperty("module-path", strings.Join(args.ModulePath, ":"))

	// Fetch package data with `spider`
	spiderData, err := lmod.FetchSpiderData(spiderExec, args.ModulePath)
	if err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Found %d unique module names", len(spiderData))

	// Populate the inventory with the `spider` data
	if err := lmod.ParseInventory(inventory, spiderData, moduleVersion); err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Parsed %d modulefiles", len(inventory.Components))

	if args.Spack {
		// TODO: Fetch Spack metadata
		// TODO: Update Lmod inventory with Spack metadata
	}

	// Resolve CPEs for each package, in order of precedence
	// TODO: Derive CPEs/PURLs for packages that are still unresolved
	// TODO: Mark packages without a CPE as unresolved

	// Validate the inventory
	if err := inventory.Validate(); err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Validated inventory")

	// Generate the CycloneDX SBOM and write to disk or STDOUT
	bom := sbom.Build(inventory)
	if err := sbom.Write(bom, args.Stdout, args.Output); err != nil {
		return 1, err
	}
	logging.DisplaySuccess("Wrote SBOM with %d components", len(inventory.Components))

	return 0, nil
}
