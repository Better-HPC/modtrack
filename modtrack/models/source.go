package models

// ComponentType is the CycloneDX component type.
type ComponentType string

const (
	TypeApplication ComponentType = "application"
	TypeLibrary     ComponentType = "library"
	TypeFramework   ComponentType = "framework"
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

// SourcedValue is a value paired with the Source that supplied it.
type SourcedValue[T any] struct {
	Value  T
	Source Source
}

// AsSourcedValue returns a SourcedValue value supplied by source.
func AsSourcedValue[T any](source Source, value T) SourcedValue[T] {
	return SourcedValue[T]{Value: value, Source: source}
}
