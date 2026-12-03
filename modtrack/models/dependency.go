package models

// Dependency records the components a single component depends on.
//
// It mirrors an entry in the CycloneDX `dependencies` section. Both fields hold
// Component.BOMRef values.
type Dependency struct {
	Ref       string
	DependsOn []string
}
