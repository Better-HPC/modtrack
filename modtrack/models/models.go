package models

// Inventory is a set of software packages discovered on a system.
type Inventory struct {
	// Installed packages keyed by Package.ID
	Packages map[string]*Package
}

// Package is a single installed software package.
type Package struct {
	ID string

	// General metadata
	CompilerName    string
	CompilerVersion string
	Description     string
	Licenses        []string
	Name            string
	Prefix          string
	Version         string
}

// AddPackage adds pkg to the inventory, replacing any package with the same ID.
func (inventory *Inventory) AddPackage(pkg *Package) {
	if inventory.Packages == nil {
		inventory.Packages = make(map[string]*Package)
	}

	inventory.Packages[pkg.ID] = pkg
}
