package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Better-HPC/modtrack/cli"
	"github.com/Better-HPC/modtrack/lmod"
	"github.com/Better-HPC/modtrack/logging"
	"github.com/Better-HPC/modtrack/sbom"
)

func main() {
	// Configure signal interception so the application terminates on SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cleanup(stop)

	// Parse CLI options and force exit the application on invalid CLI args
	parser := cli.CreateParser()
	args, err := cli.ParseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)

	// Configure logging for CLI success/failure messages
	logging.Setup(args.Verbose)

	// Initialize a new SBOM inventory
	inventory := sbom.NewInventory(args.CdxMetadata)
	inventory.AddTool(cli.Name, cli.Version)

	// Locate the `module` executable
	moduleExec := must(lmod.FindModule(args.LmodCmd))
	logging.DisplaySuccess("Found module executable: %s", moduleExec)

	// Fetch the `module` executable version
	moduleVersion := must(lmod.FetchModuleVersion(ctx, moduleExec))
	inventory.SetMetadataProperty("lmod-version", moduleVersion)
	inventory.AddTool("lmod", moduleVersion)
	logging.DisplaySuccess("Using module version: %s", moduleVersion)

	// Locate the `spider` executable
	spiderExec := must(lmod.FindSpider(args.LmodDir))
	logging.DisplaySuccess("Found spider executable: %s", spiderExec)

	// Fetch the `spider` executable version
	spiderVersion := must(lmod.FetchSpiderVersion(ctx, spiderExec))
	inventory.AddTool("spider", spiderVersion)
	logging.DisplaySuccess("Using spider version: %s", spiderVersion)

	// Fetch LMOD package data from `spider`
	spiderData := must(lmod.FetchSpiderData(ctx, spiderExec, args.ModulePath))
	logging.DisplaySuccess("Found %d unique module names", len(spiderData))

	// Populate the inventory with the spider data
	check(lmod.ParseInventory(inventory, spiderData, moduleVersion))
	inventory.SetMetadataProperty("module-path", strings.Join(args.ModulePath, ":"))
	logging.DisplaySuccess("Parsed %d modulefiles", inventory.ComponentCount())

	if args.Spack {
		// TODO: spackExec := must(spack.FindSpack(args.SpackCmd))
		// TODO: spackVersion := must(spack.FetchSpackVersion(ctx, spackExec))
		// TODO: spackData := must(spack.FetchSpackData(ctx, spackExec, args.ModulePath))
		// TODO: check(spack.ParseInventory(inventory, spackData, spackVersion))
		// TODO: inventory.AddTool("spack", spackVersion)
	}

	// Resolve CPEs for each package, in order of precedence
	// TODO: Derive CPEs/PURLs for packages that are still unresolved
	// TODO: Mark packages without a CPE as unresolved

	// Validate the inventory
	check(inventory.Validate())
	logging.DisplaySuccess("Validated inventory")

	// Generate the CycloneDX SBOM and write to disk or STDOUT
	bom := sbom.Build(inventory)
	check(sbom.Write(bom, args.Stdout, args.Output))
	logging.DisplaySuccess("Wrote SBOM with %d components", inventory.ComponentCount())
}
