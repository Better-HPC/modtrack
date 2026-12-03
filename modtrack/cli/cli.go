package cli

import (
	"errors"

	"github.com/alecthomas/kong"
)

const Name = "modtrack"
const Description = "Generate SBOMs for HPC Lmod environments."
const Version = "0.0.0"

type CLI struct {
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
}

func (cli *CLI) Validate() error {
	if !cli.Stdout && cli.Output == "" {
		return errors.New("at least one output destination is required; specify --stdout or --output")
	}

	return nil
}

func CreateParser() *kong.Kong {
	var cli CLI
	return kong.Must(&cli,
		kong.Name(Name),
		kong.Description(Description),
		kong.UsageOnError(),
		kong.ExplicitGroups([]kong.Group{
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
		}),
		kong.Vars{"version": Version})
}

func ParseArgs(parser *kong.Kong, args []string) (CLI, error) {
	_, err := parser.Parse(args)
	return parser.Model.Target.Interface().(CLI), err
}
