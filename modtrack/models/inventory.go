package models

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
)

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

func (inventory *Inventory) SortedPackages() []*Package {
	ids := slices.Sorted(maps.Keys(inventory.Packages))

	packages := make([]*Package, 0, len(ids))
	for _, id := range ids {
		packages = append(packages, inventory.Packages[id])
	}

	return packages
}

func (inventory *Inventory) Validate() error {
	var errs []error

	for _, pkg := range inventory.SortedPackages() {
		if !pkg.Type.Value.Valid() {
			errs = append(errs, fmt.Errorf("package %s: unsupported component type %q", pkg.ID, pkg.Type.Value))
		}

		for _, dep := range pkg.Dependencies.Value {
			if _, ok := inventory.Packages[dep]; !ok {
				errs = append(errs, fmt.Errorf("package %s: unknown dependency %s", pkg.ID, dep))
			}
		}
	}

	return errors.Join(errs...)
}
