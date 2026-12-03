package models

// ComponentType is the CycloneDX component type.
type ComponentType string

const (
	TypeApplication ComponentType = "application"
	TypeLibrary     ComponentType = "library"
	TypeFramework   ComponentType = "framework"
)

// Valid reports whether the type is one modtrack knows how to emit.
func (t ComponentType) Valid() bool {
	switch t {
	case TypeApplication, TypeLibrary, TypeFramework:
		return true
	}

	return false
}

// Component represents metadata for a single software installation.
//
// It mirrors an entry in the CycloneDX `components` section. Relationships
// between components are tracked separately in Inventory.Dependencies.
type Component struct {
	// Unique reference for the specific installation, used to link dependencies
	BOMRef string

	// Core metadata
	Type        SourcedValue[ComponentType]
	Name        SourcedValue[string]
	Version     SourcedValue[string]
	Description SourcedValue[string]
	Licenses    SourcedValue[[]string]

	// Identifiers for vulnerability matching
	CPE  SourcedValue[string]
	PURL SourcedValue[string]

	// Component metadata emitted as CycloneDX properties
	Properties map[string]SourcedValue[string]
}

// SetProperty records a property, ignoring unset values.
func (component *Component) SetProperty(key string, value SourcedValue[string]) {
	if !value.IsSet() {
		return
	}

	if component.Properties == nil {
		component.Properties = make(map[string]SourcedValue[string])
	}

	component.Properties[key] = value
}
