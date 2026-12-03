package sbom

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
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
	sorted := inventory.SortedComponents()
	components := make([]cdx.Component, 0, len(sorted))
	dependencies := make([]cdx.Dependency, 0, len(sorted))
	for _, component := range sorted {
		components = append(components, buildComponent(component))
		dependencies = append(dependencies, buildDependency(inventory, component.BOMRef))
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
	tools := make([]cdx.Component, 0, len(meta.Tools))
	for _, tool := range meta.Tools {
		tools = append(tools, cdx.Component{
			Type:    cdx.ComponentTypeApplication,
			Name:    tool.Name,
			Version: tool.Version,
		})
	}

	metadata := &cdx.Metadata{
		Timestamp:  meta.Timestamp.UTC().Format(time.RFC3339),
		Properties: buildProperties(meta.Properties, func(value string) string { return value }),
	}

	if len(tools) > 0 {
		metadata.Tools = &cdx.ToolsChoice{Components: &tools}
	}

	return metadata
}

func buildComponent(component *models.Component) cdx.Component {
	return cdx.Component{
		BOMRef:      component.BOMRef,
		Type:        cdx.ComponentType(component.Type.Value),
		Name:        component.Name.Value,
		Version:     component.Version.Value,
		Description: component.Description.Value,
		CPE:         component.CPE.Value,
		PackageURL:  component.PURL.Value,
		Licenses:    buildLicenses(component.Licenses.Value),
		Properties:  buildProperties(component.Properties, func(value models.SourcedValue[string]) string { return value.Value }),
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

// buildProperties emits properties ordered by key, using text to extract each
// value. Returns nil when there are none.
func buildProperties[V any](properties map[string]V, text func(V) string) *[]cdx.Property {
	if len(properties) == 0 {
		return nil
	}

	converted := make([]cdx.Property, 0, len(properties))
	for _, key := range slices.Sorted(maps.Keys(properties)) {
		converted = append(converted, cdx.Property{
			Name:  propertyPrefix + key,
			Value: text(properties[key]),
		})
	}

	return &converted
}

// buildDependency returns the dependency graph entry for the component `ref`.
//
// Every component gets an entry, even without recorded dependencies, so consumers can
// distinguish "no dependencies" from "dependencies unknown".
func buildDependency(inventory *models.Inventory, ref string) cdx.Dependency {
	dependency := cdx.Dependency{Ref: ref}

	if recorded, ok := inventory.Dependencies[ref]; ok && len(recorded.DependsOn) > 0 {
		refs := slices.Sorted(slices.Values(recorded.DependsOn))
		dependency.Dependencies = &refs
	}

	return dependency
}
