package sbom

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/google/uuid"

	"github.com/Better-HPC/modtrack/models"
)

// Property namespace for values that have no native CycloneDX field.
const propertyPrefix = "modtrack:"

// Build converts an inventory into a CycloneDX BOM.
//
// The inventory is assumed to be valid. Callers should check it with
// `Inventory.Validate` first, otherwise the SBOM may contain dangling
// dependency references or unsupported component types.
func Build(inventory *models.Inventory) *cdx.BOM {
	packages := inventory.SortedPackages()
	components := make([]cdx.Component, 0, len(packages))
	dependencies := make([]cdx.Dependency, 0, len(packages))
	for _, pkg := range packages {
		components = append(components, buildComponent(pkg))
		dependencies = append(dependencies, buildDependency(pkg))
	}

	bom := cdx.NewBOM()
	bom.SerialNumber = "urn:uuid:" + uuid.NewString()
	bom.Metadata = buildMetadata(inventory.Metadata)
	bom.Components = &components
	bom.Dependencies = &dependencies

	return bom
}

// Write encodes bom as pretty-printed JSON to stdout and/or the file at path.
//
// An empty path disables file output.
func Write(bom *cdx.BOM, stdout bool, path string) error {
	if stdout {
		if err := encode(bom, os.Stdout); err != nil {
			return fmt.Errorf("could not write SBOM to stdout: %w", err)
		}
	}

	if path == "" {
		return nil
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("could not create SBOM file: %w", err)
	}

	if err := encode(bom, file); err != nil {
		_ = file.Close()
		return fmt.Errorf("could not write SBOM to %s: %w", path, err)
	}

	return file.Close()
}

func encode(bom *cdx.BOM, writer io.Writer) error {
	encoder := cdx.NewBOMEncoder(writer, cdx.BOMFileFormatJSON)
	encoder.SetPretty(true)
	return encoder.Encode(bom)
}

func buildMetadata(meta models.Metadata) *cdx.Metadata {
	properties := []cdx.Property{
		{Name: propertyPrefix + "lmod-version", Value: meta.LmodVersion},
		{Name: propertyPrefix + "module-path", Value: strings.Join(meta.ModulePath, ":")},
	}

	return &cdx.Metadata{
		Timestamp: meta.Timestamp.UTC().Format(time.RFC3339),
		Tools: &cdx.ToolsChoice{
			Components: &[]cdx.Component{{
				Type:    cdx.ComponentTypeApplication,
				Name:    meta.ToolName,
				Version: meta.ToolVersion,
			}},
		},
		Properties: &properties,
	}
}

func buildComponent(pkg *models.Package) cdx.Component {
	return cdx.Component{
		BOMRef:      pkg.ID,
		Type:        cdx.ComponentType(pkg.Type.Value),
		Name:        pkg.Name.Value,
		Version:     pkg.Version.Value,
		Description: pkg.Description.Value,
		CPE:         pkg.CPE.Value,
		PackageURL:  pkg.PURL.Value,
		Licenses:    buildLicenses(pkg.Licenses.Value),
		Properties:  buildProperties(pkg.Properties),
	}
}

// buildLicenses emits each license as a free-text name, skipping empty values.
// Returns nil when there is nothing to emit.
func buildLicenses(licenses []string) *cdx.Licenses {
	choices := make(cdx.Licenses, 0, len(licenses))
	for _, name := range licenses {
		if name != "" {
			choices = append(choices, cdx.LicenseChoice{License: &cdx.License{Name: name}})
		}
	}

	if len(choices) == 0 {
		return nil
	}

	return &choices
}

// buildProperties emits package properties ordered by key. Returns nil when
// there are none.
func buildProperties(properties map[string]models.SourcedValue[string]) *[]cdx.Property {
	if len(properties) == 0 {
		return nil
	}

	converted := make([]cdx.Property, 0, len(properties))
	for _, key := range slices.Sorted(maps.Keys(properties)) {
		converted = append(converted, cdx.Property{
			Name:  propertyPrefix + key,
			Value: properties[key].Value,
		})
	}

	return &converted
}

// buildDependency returns the dependency graph entry for pkg.
//
// Every component gets an entry, even without dependencies, so consumers can
// distinguish "no dependencies" from "dependencies unknown".
func buildDependency(pkg *models.Package) cdx.Dependency {
	dependency := cdx.Dependency{Ref: pkg.ID}

	if len(pkg.Dependencies.Value) > 0 {
		refs := slices.Sorted(slices.Values(pkg.Dependencies.Value))
		dependency.Dependencies = &refs
	}

	return dependency
}
