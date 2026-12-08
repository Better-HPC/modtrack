package models

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	cdx "github.com/CycloneDX/cyclonedx-go"
)

// PropertyPrefix is the property namespace for values that have no native CycloneDX field.
const PropertyPrefix = "modtrack:"

// Inventory is a set of software installations discovered on a system.
//
// Its fields mirror the sections of a CycloneDX BOM. Populate it with the
// `Add` and `Set` builder methods, then check it with Validate.
type Inventory struct {
	Metadata *cdx.Metadata

	// Installed components keyed by Component.BOMRef
	Components map[string]*Component

	// Dependency edges keyed by Dependency.Ref
	Dependencies map[string]*Dependency
}

// NewInventory returns an empty inventory timestamped with the current time.
//
// The inventory takes ownership of base, which holds user-supplied CycloneDX
// metadata and may be nil. Builder methods edit it in place.
func NewInventory(base *cdx.Metadata) *Inventory {
	if base == nil {
		base = &cdx.Metadata{}
	}

	base.Timestamp = time.Now().UTC().Format(time.RFC3339)

	return &Inventory{Metadata: base}
}

// AddTool records a tool that contributed to the inventory.
//
// The tool is appended after any tools already present in the metadata.
func (inventory *Inventory) AddTool(name, version string) {
	if inventory.Metadata.Tools == nil {
		inventory.Metadata.Tools = &cdx.ToolsChoice{}
	}

	tools := inventory.Metadata.Tools

	var components []cdx.Component
	if tools.Components != nil {
		components = *tools.Components
	}

	components = append(components, cdx.Component{
		Type:    cdx.ComponentTypeApplication,
		Name:    name,
		Version: version,
	})
	tools.Components = &components
}

// SetMetadataProperty records an inventory-level property, ignoring empty values.
//
// The key is placed in the modtrack namespace. An existing property with the
// same name is replaced, otherwise the property is appended.
func (inventory *Inventory) SetMetadataProperty(key, value string) {
	if value == "" {
		return
	}

	name := PropertyPrefix + key

	var properties []cdx.Property
	if inventory.Metadata.Properties != nil {
		properties = *inventory.Metadata.Properties
	}

	index := slices.IndexFunc(properties, func(property cdx.Property) bool { return property.Name == name })
	if index >= 0 {
		properties[index].Value = value
	} else {
		properties = append(properties, cdx.Property{Name: name, Value: value})
	}

	inventory.Metadata.Properties = &properties
}

// AddComponent adds component to the inventory, replacing any component with the same BOMRef.
func (inventory *Inventory) AddComponent(component *Component) {
	if inventory.Components == nil {
		inventory.Components = make(map[string]*Component)
	}

	inventory.Components[component.BOMRef] = component
}

// AddDependency records that the component `ref` depends on each BOMRef in dependsOn.
//
// Repeated calls for the same ref accumulate, and duplicate edges are ignored.
// Calling without any dependsOn IDs records that `ref` is known to have no
// dependencies, which is distinct from never calling AddDependency for it.
func (inventory *Inventory) AddDependency(ref string, dependsOn ...string) {
	if inventory.Dependencies == nil {
		inventory.Dependencies = make(map[string]*Dependency)
	}

	dependency, ok := inventory.Dependencies[ref]
	if !ok {
		dependency = &Dependency{Ref: ref}
		inventory.Dependencies[ref] = dependency
	}

	for _, target := range dependsOn {
		if !slices.Contains(dependency.DependsOn, target) {
			dependency.DependsOn = append(dependency.DependsOn, target)
		}
	}
}

// SortedComponents returns the components ordered by BOMRef.
func (inventory *Inventory) SortedComponents() []*Component {
	refs := slices.Sorted(maps.Keys(inventory.Components))

	components := make([]*Component, 0, len(refs))
	for _, ref := range refs {
		components = append(components, inventory.Components[ref])
	}

	return components
}

// Validate reports every unsupported component type and dangling dependency reference.
func (inventory *Inventory) Validate() error {
	var errs []error

	for _, component := range inventory.SortedComponents() {
		if !component.Type.Value.Valid() {
			errs = append(errs, fmt.Errorf("component %s: unsupported component type %q", component.BOMRef, component.Type.Value))
		}
	}

	for _, ref := range slices.Sorted(maps.Keys(inventory.Dependencies)) {
		if _, ok := inventory.Components[ref]; !ok {
			errs = append(errs, fmt.Errorf("dependency %s: unknown component", ref))
		}

		for _, target := range inventory.Dependencies[ref].DependsOn {
			if _, ok := inventory.Components[target]; !ok {
				errs = append(errs, fmt.Errorf("component %s: unknown dependency %s", ref, target))
			}
		}
	}

	return errors.Join(errs...)
}
