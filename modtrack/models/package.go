package models

// Package represents metadata for a single package installation.
type Package struct {
	// Unique identifier for the specific installation
	ID string

	// Core metadata
	Type        SourcedValue[ComponentType]
	Name        SourcedValue[string]
	Version     SourcedValue[string]
	Description SourcedValue[string]
	Licenses    SourcedValue[[]string]

	// Identifiers for vulnerability matching
	CPE  SourcedValue[string]
	PURL SourcedValue[string]

	// Package metadata emitted as CycloneDX properties
	Properties map[string]SourcedValue[string]

	// IDs of the packages this package depends on
	Dependencies SourcedValue[[]string]
}

// SetProperty records a property, ignoring unset values.
func (pkg *Package) SetProperty(key string, value SourcedValue[string]) {
	if !value.IsSet() {
		return
	}

	if pkg.Properties == nil {
		pkg.Properties = make(map[string]SourcedValue[string])
	}

	pkg.Properties[key] = value
}
