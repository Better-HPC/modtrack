package models

import "time"

// Metadata describes the inventory provenance.
type Metadata struct {
	ToolName    string
	ToolVersion string
	LmodVersion string
	ModulePath  []string
	Timestamp   time.Time
}

// Inventory is a set of software installations discovered on a system.
type Inventory struct {
	Metadata Metadata

	// Installed packages keyed by Package.ID
	Packages map[string]*Package
}

// AddPackage adds pkg to the inventory, replacing any package with the same ID.
func (inventory *Inventory) AddPackage(pkg *Package) {
	if inventory.Packages == nil {
		inventory.Packages = make(map[string]*Package)
	}

	inventory.Packages[pkg.ID] = pkg
}
