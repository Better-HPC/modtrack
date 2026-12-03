package models

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
)

// Inventory is a set of software installations discovered on a system.
//
// Its fields mirror the sections of a CycloneDX BOM. Populate it with the
// `Add` and `Set` builder methods, then check it with Validate.
type Inventory struct {
	Metadata Metadata

	// Installed components keyed by Component.BOMRef
	Components map[string]*Component

	// Dependency edges keyed by Dependency.Ref
	Dependencies map[string]*Dependency
}

// NewInventory returns an empty inventory timestamped with the current time.
func NewInventory() *Inventory {
	return &Inventory{Metadata: Metadata{Timestamp: time.Now().UTC()}}
}

// AddTool records a tool that contributed to the inventory.
func (inventory *Inventory) AddTool(name, version string) {
	inventory.Metadata.Tools = append(inventory.Metadata.Tools, Tool{Name: name, Version: version})
}

// SetMetadataProperty records an inventory-level property, ignoring empty values.
func (inventory *Inventory) SetMetadataProperty(key, value string) {
	if value == "" {
		return
	}

	if inventory.Metadata.Properties == nil {
		inventory.Metadata.Properties = make(map[string]string)
	}

	inventory.Metadata.Properties[key] = value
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
