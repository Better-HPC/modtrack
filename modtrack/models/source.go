package models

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

// IsSet reports whether a source supplied a value.
func (v SourcedValue[T]) IsSet() bool {
	return v.Source != ""
}

// ValueOr returns the value if it is set, otherwise fallback.
func (v SourcedValue[T]) ValueOr(fallback T) T {
	if v.IsSet() {
		return v.Value
	}

	return fallback
}

// Or returns v if it is set, otherwise other.
func (v SourcedValue[T]) Or(other SourcedValue[T]) SourcedValue[T] {
	if v.IsSet() {
		return v
	}

	return other
}

// AsSourcedValue returns a SourcedValue value supplied by source.
func AsSourcedValue[T any](source Source, value T) SourcedValue[T] {
	return SourcedValue[T]{Value: value, Source: source}
}
