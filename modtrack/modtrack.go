// CycloneDX SBOM generation for HPC software environments managed by Lmod.
//
// This application leverages a functional architecture designed to minimize
// the use of high level abstractions. Each step of the application (fetching
// package data, building the SBOM, etc.) is exposed as a standalone function
// with no knowledge of the wider pipeline. The main function chains these
// steps together in order, relying on must / check helper utilities to verify
// successful execution. Since the pipeline is both rigid and linear, this
// allows main to serve as a flat, readable outline for the application.
package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Better-HPC/modtrack/cli"
	"github.com/Better-HPC/modtrack/lmod"
	"github.com/Better-HPC/modtrack/sbom"
)

// cleanup releases signal handlers and terminates the process.
//
// This method is expected to be deferred at the start of the application.
// It is responsible for cleaning up any application processes and
// displaying any error messages to the user.
func cleanup(stop context.CancelFunc) {
	stop()

	code := 0
	if rec := recover(); rec != nil {
		fail, ok := rec.(failure)
		if !ok {
			panic(rec)
		}

		cli.ReportFailure(fail.err)
		code = 1
	}

	os.Exit(code)
}

// main is the application entrypoint and defines the execution order for each processing step.
func main() {
	// Configure signal interception so the application terminates on SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cleanup(stop)

	// Parse CLI options and force exit the application on invalid CLI args
	parser := cli.CreateParser()
	args, err := cli.ParseArgs(parser, os.Args[1:])
	parser.FatalIfErrorf(err)

	// Configure CLI output for success/failure messages
	cli.ConfigureOutput(args.Verbose)

	// Initialize a new SBOM inventory
	inventory := sbom.NewInventory(args.CdxMetadata)
	inventory.AddTool(cli.Name, cli.Version)

	// Locate the `module` executable
	moduleExec := must(lmod.FindModule(args.LmodCmd))
	cli.ReportSuccess("Found module executable: %s", moduleExec)

	// Fetch the `module` executable version
	moduleVersion := must(lmod.FetchModuleVersion(ctx, moduleExec))
	inventory.SetMetadataProperty("lmod-version", moduleVersion)
	inventory.AddTool("lmod", moduleVersion)
	cli.ReportSuccess("Using module version: %s", moduleVersion)

	// Locate the `spider` executable
	spiderExec := must(lmod.FindSpider(args.LmodDir))
	cli.ReportSuccess("Found spider executable: %s", spiderExec)

	// Fetch the `spider` executable version
	spiderVersion := must(lmod.FetchSpiderVersion(ctx, spiderExec))
	inventory.AddTool("spider", spiderVersion)
	cli.ReportSuccess("Using spider version: %s", spiderVersion)

	// Fetch LMOD package data from `spider`
	spiderData := must(lmod.FetchSpiderData(ctx, spiderExec, args.ModulePath))
	cli.ReportSuccess("Found %d unique module names", len(spiderData))

	// Populate the inventory with the spider data
	check(lmod.ParseInventory(inventory, spiderData, moduleVersion))
	inventory.SetMetadataProperty("module-path", strings.Join(args.ModulePath, ":"))
	cli.ReportSuccess("Parsed %d modulefiles", inventory.ComponentCount())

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
	cli.ReportSuccess("Validated inventory")

	// Generate the CycloneDX SBOM and write to disk or STDOUT
	bom := sbom.Build(inventory)
	check(sbom.Write(bom, args.Stdout, args.Output))
	cli.ReportSuccess("Wrote SBOM with %d components", inventory.ComponentCount())
}
