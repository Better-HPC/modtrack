package models

// ExternalReference is a link to a resource related to a package.
type ExternalReference struct {
	// CycloneDX reference type, e.g. "website" or "vcs"
	Type string
	URL  string
}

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

	// Related resources (homepage, source repository, etc.)
	References SourcedValue[[]ExternalReference]

	// Identifiers for vulnerability matching
	CPE  SourcedValue[string]
	PURL SourcedValue[string]

	// Build and install metadata, emitted as CycloneDX properties
	CompilerName    SourcedValue[string]
	CompilerVersion SourcedValue[string]
	Modulefile      SourcedValue[string]
	Prefix          SourcedValue[string]

	// IDs of the packages this package depends on
	Dependencies SourcedValue[[]string]
}
