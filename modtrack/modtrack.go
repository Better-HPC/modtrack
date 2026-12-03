package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/Better-HPC/modtrack/cli"
	"github.com/Better-HPC/modtrack/lmod"
	"github.com/Better-HPC/modtrack/logging"
	"github.com/Better-HPC/modtrack/models"
	"github.com/Better-HPC/modtrack/sbom"
)

func main() {
	parser := cli.CreateParser()

	// Force exit on bad CLI args
	args, err := cli.ParseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)

	// Configure and launch the application
	logging.Setup(args.Verbose)
	if err := run(args); err != nil {
		logging.DisplayError(err)
		os.Exit(1)
	}
}

// run generates an SBOM using the parsed CLI options.
func run(args cli.Options) error {
	// Catch user signals to ensure application is exited on CTRL+C
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)
	defer stop()

	// TODO: Drop this once spack support is added
	if args.Spack {
		return errors.New("Spack is not yet supported")
	}

	// Locate the `module` executable
	moduleExec, err := lmod.FindModule(args.LmodCmd)
	if err != nil {
		return err
	}
	logging.DisplayStatus("Found module executable: %s", moduleExec)

	// Fetch the `module` version
	moduleVersion, err := lmod.FetchModuleVersion(ctx, moduleExec)
	if err != nil {
		return err
	}
	logging.DisplayStatus("Using module version: %s", moduleVersion)

	// Locate the `spider` executable
	spiderExec, err := lmod.FindSpider(args.LmodDir)
	if err != nil {
		return err
	}
	logging.DisplayStatus("Found spider executable: %s", spiderExec)

	// Fetch the `spider` version
	spiderVersion, err := lmod.FetchSpiderVersion(ctx, spiderExec)
	if err != nil {
		return err
	}
	logging.DisplayStatus("Using spider version: %s", spiderVersion)

	// Initialize an empty inventory and record its provenance
	// TODO: Add metadata to inventory
	inventory := models.NewInventory()

	// Fetch package data with `spider`
	spiderData, err := lmod.FetchSpiderData(ctx, spiderExec, args.ModulePath)
	if err != nil {
		return err
	}
	logging.DisplayStatus("Found %d unique module names", len(spiderData))

	// Populate the inventory with the `spider` data
	err = lmod.ParseInventory(inventory, spiderData, moduleVersion)
	if err != nil {
		return err
	}
	logging.DisplayStatus("Parsed %d modulefiles", len(inventory.Components))

	if args.Spack {
		// TODO: Fetch Spack metadata
		// TODO: Update Lmod inventory with Spack metadata
	}

	// Resolve CPEs for each package, in order of precedence
	// TODO: Derive CPEs/PURLs for packages that are still unresolved
	// TODO: Mark packages without a CPE as unresolved

	// Validate the inventory
	err = inventory.Validate()
	if err != nil {
		return err
	}
	logging.DisplayStatus("Validated inventory")

	// Generate the CycloneDX SBOM and write to disk or STDOUT
	bom := sbom.Build(inventory)
	err = sbom.Write(bom, args.Stdout, args.Output)
	if err != nil {
		return err
	}
	logging.DisplayStatus("Wrote SBOM with %d components", len(inventory.Components))

	return nil
}
