package sbom

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	cdx "github.com/CycloneDX/cyclonedx-go"
)

// Source identifies the data source or process used to determine a value.
type Source string

const (
	SourceLmod       Source = "lmod"       // Lmod output
	SourceSpack      Source = "spack"      // Spack metadata
	SourceMapping    Source = "mapping"    // CPE/PURL mapping file
	SourceModulefile Source = "modulefile" // module file `whatis` field
	SourceDerived    Source = "derived"    // Derived dynamically
)

// PropertyPrefix is the property namespace for values that have no native CycloneDX field.
const PropertyPrefix = "modtrack:"

// provenancePrefix is the property namespace for component value provenance.
const provenancePrefix = PropertyPrefix + "source:"

// baselineSource is the source assumed for component values without a provenance property.
//
// Provenance is only emitted for values supplied by other sources, which keeps
// the SBOM small and highlights the values that were resolved or overridden.
const baselineSource = SourceLmod

// Field identifies a component field whose provenance is tracked.
type Field string

const (
	FieldType        Field = "type"
	FieldName        Field = "name"
	FieldVersion     Field = "version"
	FieldDescription Field = "description"
	FieldLicenses    Field = "licenses"
	FieldCPE         Field = "cpe"
	FieldPURL        Field = "purl"
)

// trackedFields lists the fields with provenance, in output order.
var trackedFields = []Field{
	FieldType,
	FieldName,
	FieldVersion,
	FieldDescription,
	FieldLicenses,
	FieldCPE,
	FieldPURL,
}

// supportedTypes lists the component types modtrack knows how to emit.
var supportedTypes = []cdx.ComponentType{
	cdx.ComponentTypeApplication,
	cdx.ComponentTypeLibrary,
	cdx.ComponentTypeFramework,
}

// entry is a component along with the source of each of its tracked values.
type entry struct {
	component cdx.Component
	sources   map[Field]Source
}

// Inventory is a set of software installations discovered on a system.
//
// Metadata and components are stored as CycloneDX structures. The data is
// populated through the builder methods, which edit the CycloneDX values and
// record the Source of each value alongside them. Sources are used to resolve
// conflicts between data providers, and are emitted as component properties
// when a value did not come from the baseline source. Create instances with
// NewInventory, which is the only supported initializer.
type Inventory struct {
	metadata cdx.Metadata

	// Installed components keyed by BOMRef
	entries map[string]*entry
}

// NewInventory returns an empty inventory timestamped with the current time.
//
// The base argument holds user-supplied CycloneDX metadata and may be nil.
// It is copied, so the caller's value is never modified.
func NewInventory(base *cdx.Metadata) *Inventory {
	var metadata cdx.Metadata
	if base != nil {
		metadata = *base
	}

	metadata.Timestamp = time.Now().UTC().Format(time.RFC3339)

	return &Inventory{
		metadata: metadata,
		entries:  make(map[string]*entry),
	}
}

// upsertProperty returns a copy of properties with the property `name` set to value.
//
// An existing property with the same name is replaced, otherwise the property
// is appended. The properties argument may be nil and is never modified.
func upsertProperty(properties *[]cdx.Property, name, value string) *[]cdx.Property {
	var updated []cdx.Property
	if properties != nil {
		updated = slices.Clone(*properties)
	}

	index := slices.IndexFunc(updated, func(property cdx.Property) bool { return property.Name == name })
	if index >= 0 {
		updated[index].Value = value
	} else {
		updated = append(updated, cdx.Property{Name: name, Value: value})
	}

	return &updated
}

// Metadata returns the inventory's CycloneDX metadata.
//
// The inventory retains ownership of the value. Use the builder methods to modify it.
func (inventory *Inventory) Metadata() *cdx.Metadata {
	return &inventory.metadata
}

// AddTool records a tool that contributed to the inventory.
//
// The tool is appended after any tools already present in the metadata.
func (inventory *Inventory) AddTool(name, version string) {
	var tools cdx.ToolsChoice
	if inventory.metadata.Tools != nil {
		tools = *inventory.metadata.Tools
	}

	var components []cdx.Component
	if tools.Components != nil {
		components = slices.Clone(*tools.Components)
	}

	components = append(components, cdx.Component{
		Type:    cdx.ComponentTypeApplication,
		Name:    name,
		Version: version,
	})

	tools.Components = &components
	inventory.metadata.Tools = &tools
}

// SetMetadataProperty records an inventory-level property, ignoring empty values.
//
// The key is placed in the modtrack namespace.
func (inventory *Inventory) SetMetadataProperty(key, value string) {
	if value == "" {
		return
	}

	inventory.metadata.Properties = upsertProperty(inventory.metadata.Properties, PropertyPrefix+key, value)
}

// ensure returns the entry for the component `ref`, creating it if needed.
func (inventory *Inventory) ensure(ref string) *entry {
	e, ok := inventory.entries[ref]
	if !ok {
		e = &entry{component: cdx.Component{BOMRef: ref}, sources: make(map[Field]Source)}
		inventory.entries[ref] = e
	}

	return e
}

// record applies an edit to the component `ref` and tags the field's source.
func (inventory *Inventory) record(ref string, field Field, source Source, apply func(*cdx.Component)) {
	e := inventory.ensure(ref)
	apply(&e.component)
	e.sources[field] = source
}

// setString records a string field of the component `ref`, ignoring empty values.
func (inventory *Inventory) setString(ref string, field Field, source Source, value string, target func(*cdx.Component) *string) {
	if value == "" {
		return
	}

	inventory.record(ref, field, source, func(component *cdx.Component) { *target(component) = value })
}

// SetType records the type of the component `ref`.
//
// The component is created if it does not exist. Empty values are ignored,
// as are the other `Set` methods. A value set again replaces the previous one.
func (inventory *Inventory) SetType(ref string, source Source, value cdx.ComponentType) {
	if value == "" {
		return
	}

	inventory.record(ref, FieldType, source, func(component *cdx.Component) { component.Type = value })
}

// SetName records the name of the component `ref`.
func (inventory *Inventory) SetName(ref string, source Source, value string) {
	inventory.setString(ref, FieldName, source, value, func(c *cdx.Component) *string { return &c.Name })
}

// SetVersion records the version of the component `ref`.
func (inventory *Inventory) SetVersion(ref string, source Source, value string) {
	inventory.setString(ref, FieldVersion, source, value, func(c *cdx.Component) *string { return &c.Version })
}

// SetDescription records the description of the component `ref`.
func (inventory *Inventory) SetDescription(ref string, source Source, value string) {
	inventory.setString(ref, FieldDescription, source, value, func(c *cdx.Component) *string { return &c.Description })
}

// SetCPE records the CPE identifier of the component `ref`.
func (inventory *Inventory) SetCPE(ref string, source Source, value string) {
	inventory.setString(ref, FieldCPE, source, value, func(c *cdx.Component) *string { return &c.CPE })
}

// SetPURL records the package URL of the component `ref`.
func (inventory *Inventory) SetPURL(ref string, source Source, value string) {
	inventory.setString(ref, FieldPURL, source, value, func(c *cdx.Component) *string { return &c.PackageURL })
}

// SetLicenses records the licenses of the component `ref` as free-text names.
//
// Empty names are skipped, and nothing is recorded when no names remain.
func (inventory *Inventory) SetLicenses(ref string, source Source, names ...string) {
	choices := make(cdx.Licenses, 0, len(names))
	for _, name := range names {
		if name != "" {
			choices = append(choices, cdx.LicenseChoice{License: &cdx.License{Name: name}})
		}
	}

	if len(choices) == 0 {
		return
	}

	inventory.record(ref, FieldLicenses, source, func(component *cdx.Component) { component.Licenses = &choices })
}

// SetProperty records a property on the component `ref`, ignoring empty values.
//
// The key is placed in the modtrack namespace. An existing property with the
// same key is replaced, otherwise the property is appended. Property sources
// are not tracked.
func (inventory *Inventory) SetProperty(ref, key, value string) {
	if value == "" {
		return
	}

	component := &inventory.ensure(ref).component
	component.Properties = upsertProperty(component.Properties, PropertyPrefix+key, value)
}

// SourceOf returns the Source that supplied a value for the component `ref`.
//
// The boolean result is false when no value has been recorded for the field.
// Callers can use it to implement precedence between data providers.
func (inventory *Inventory) SourceOf(ref string, field Field) (Source, bool) {
	e, ok := inventory.entries[ref]
	if !ok {
		return "", false
	}

	source, ok := e.sources[field]
	return source, ok
}

// ComponentCount returns the number of components in the inventory.
func (inventory *Inventory) ComponentCount() int {
	return len(inventory.entries)
}

// snapshot returns a copy of the entry's component, ready for output.
//
// Provenance properties are added for each tracked value that did not come
// from the baseline source. Property and license lists are copied, so
// the result can be modified without affecting the inventory.
func snapshot(e *entry) cdx.Component {
	component := e.component

	var properties []cdx.Property
	if component.Properties != nil {
		properties = slices.Clone(*component.Properties)
	}

	for _, field := range trackedFields {
		source, ok := e.sources[field]
		if !ok || source == baselineSource {
			continue
		}

		properties = append(properties, cdx.Property{
			Name:  provenancePrefix + string(field),
			Value: string(source),
		})
	}

	component.Properties = nil
	if len(properties) > 0 {
		component.Properties = &properties
	}

	if component.Licenses != nil {
		licenses := slices.Clone(*component.Licenses)
		component.Licenses = &licenses
	}

	return component
}

// Component returns an output-ready copy of the component `ref`.
func (inventory *Inventory) Component(ref string) (cdx.Component, bool) {
	e, ok := inventory.entries[ref]
	if !ok {
		return cdx.Component{}, false
	}

	return snapshot(e), true
}

// SortedComponents returns output-ready copies of the components ordered by BOMRef.
func (inventory *Inventory) SortedComponents() []cdx.Component {
	refs := slices.Sorted(maps.Keys(inventory.entries))

	components := make([]cdx.Component, 0, len(refs))
	for _, ref := range refs {
		components = append(components, snapshot(inventory.entries[ref]))
	}

	return components
}

// Validate reports every unsupported component type.
func (inventory *Inventory) Validate() error {
	var errs []error

	for _, ref := range slices.Sorted(maps.Keys(inventory.entries)) {
		componentType := inventory.entries[ref].component.Type
		if !slices.Contains(supportedTypes, componentType) {
			errs = append(errs, fmt.Errorf("component %s: unsupported component type %q", ref, componentType))
		}
	}

	return errors.Join(errs...)
}
