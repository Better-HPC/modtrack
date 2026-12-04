// Package cli defines the `modtrack` command-line interface and argument parsing logic.
//
// This package is a thin layer over the Kong package. [CreateParser] builds a
// parser from the [Options] definitions, and [ParseArgs] uses it to populate an
// [Options] value from raw arguments. Argument validation is defined in
// [Options.Validate] and is called automatically by Kong when parsing arguments.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/alecthomas/kong"
)

// Name is the application name.
const Name = "modtrack"

// Description is the one-line application summary shown in help output.
const Description = "Generate SBOMs for HPC Lmod environments."

// Version is the application version.
const Version = "0.0.0"

// groups defines help text for CLI argument groups.
var groups = []kong.Group{
	{
		Key:         "discovery",
		Title:       "Discovery:",
		Description: "Control where modtrack looks for installed software.",
	},
	{
		Key:         "output",
		Title:       "Output:",
		Description: "Choose where the generated SBOM is written.",
	},
	{
		Key:         "metadata",
		Title:       "Metadata:",
		Description: "Optionally add CycloneDX metadata to the SBOM. Each value is a JSON string.",
	},
}

// Options is the set of command-line options accepted by modtrack.
type Options struct {
	// General options
	Version kong.VersionFlag `help:"Display the application version."`
	Verbose bool             `help:"Display status messages using STDERR."`

	// Discovery options
	ModulePath []string `help:"Lmod module path(s) to scan." sep:":" env:"MODULEPATH" group:"discovery"`
	LmodCmd    string   `name:"lmod-cmd" help:"Lmod executable (or command name) to use." env:"LMOD_CMD" placeholder:"CMD" group:"discovery"`
	LmodDir    string   `name:"lmod-dir" help:"Lmod installation directory." type:"path" env:"LMOD_DIR" placeholder:"DIR" group:"discovery"`
	Spack      bool     `help:"Enable Spack metadata discovery." group:"discovery"`

	// SBOM output options
	Stdout bool   `help:"Write the SBOM to stdout." group:"output"`
	Output string `help:"Write the SBOM to a file." type:"path" group:"output"`

	// Metadata options, mirroring the CycloneDX metadata schema
	Lifecycles              string `name:"lifecycles" help:"JSON array of lifecycle phases (metadata.lifecycles)." placeholder:"JSON" group:"metadata"`
	Authors                 string `name:"authors" help:"JSON array of SBOM authors (metadata.authors)." placeholder:"JSON" group:"metadata"`
	Component               string `name:"component" help:"JSON object describing the system or inventory (metadata.component)." placeholder:"JSON" group:"metadata"`
	Manufacturer            string `name:"manufacturer" help:"JSON object describing the organization generating the SBOM (metadata.manufacturer)." placeholder:"JSON" group:"metadata"`
	Supplier                string `name:"supplier" help:"JSON object describing the organization supplying the described system (metadata.supplier)." placeholder:"JSON" group:"metadata"`
	Licenses                string `name:"licenses" help:"JSON array of licenses covering the SBOM data (metadata.licenses)." placeholder:"JSON" group:"metadata"`
	Properties              string `name:"properties" help:"JSON array of name-value pairs (metadata.properties)." placeholder:"JSON" group:"metadata"`
	DistributionConstraints string `name:"distribution-constraints" help:"JSON object of SBOM distribution constraints (metadata.distributionConstraints)." placeholder:"JSON" group:"metadata"`

	// CdxMetadata is the CycloneDX metadata decoded from user provided metadata options.
	CdxMetadata *cdx.Metadata `kong:"-"`
}

// Validate checks parsed CLI options for invalid values or combinations.
func (o *Options) Validate() error {
	if !o.Stdout && o.Output == "" {
		return errors.New("at least one output destination is required; specify --stdout or --output")
	}

	if o.LmodCmd == "" {
		return errors.New("the `module` executable is required; specify --lmod-cmd or set $LMOD_CMD")
	}

	if o.LmodDir == "" {
		return errors.New("the Lmod install directory is required; specify --lmod-dir or set $LMOD_DIR")
	}

	return nil
}

// parseMetadata decodes the metadata options into a single CycloneDX metadata object.
//
// Metadata options are decoded into their matching cyclonedx-go structures, ensuring
// values are well-formed JSON matching the CycloneDX library's data model. No further
// validation is performed. Unknown keys, missing required fields, and in enumerated
// values are not checked against the CycloneDX schema.
func (o *Options) parseMetadata() (*cdx.Metadata, error) {
	metadata := &cdx.Metadata{}

	// Pair each option with its CLI flag and destination field in the metadata object
	options := []struct {
		flag   string
		value  string
		target any
	}{
		{"--lifecycles", o.Lifecycles, &metadata.Lifecycles},
		{"--authors", o.Authors, &metadata.Authors},
		{"--component", o.Component, &metadata.Component},
		{"--manufacturer", o.Manufacturer, &metadata.Manufacturer},
		{"--supplier", o.Supplier, &metadata.Supplier},
		{"--licenses", o.Licenses, &metadata.Licenses},
		{"--properties", o.Properties, &metadata.Properties},
		{"--distribution-constraints", o.DistributionConstraints, &metadata.DistributionConstraints},
	}

	for _, option := range options {
		if option.value == "" {
			continue
		}

		if err := json.Unmarshal([]byte(option.value), option.target); err != nil {
			return nil, fmt.Errorf("Could not parse metadata flag %s: %w", option.flag, err)
		}
	}

	return metadata, nil
}

// CreateParser returns a Kong CLI parser pre-configured with the modtrack interface.
func CreateParser() *kong.Kong {
	var options Options
	return kong.Must(&options,
		kong.Name(Name),
		kong.Description(Description),
		kong.UsageOnError(),
		kong.ExplicitGroups(groups),
		kong.Vars{"version": Version})
}

// ParseArgs parses CLI arguments and returns the populated Options.
func ParseArgs(parser *kong.Kong, args []string) (Options, error) {
	_, err := parser.Parse(args)
	options := parser.Model.Target.Interface().(Options)
	if err != nil {
		return Options{}, err
	}

	options.CdxMetadata, err = options.parseMetadata()
	if err != nil {
		return Options{}, err
	}
	return options, err
}
