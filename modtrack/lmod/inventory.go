package lmod

import (
	"fmt"
	"strings"

	"github.com/Better-HPC/modtrack/models"
)

// Type for functions used to populate an Inventory from lmod JSON output.
type spiderParser func(inventory *models.Inventory, data map[string]any) error

// Parsers keyed by Lmod major version.
var spiderParsers = map[string]spiderParser{
	"7": parseSpiderLmod7,
	"8": parseSpiderLmod7,
	"9": parseSpiderLmod7,
}

// ParseLmodInventory adds the packages described by spider JSON data to inventory.
func ParseLmodInventory(inventory *models.Inventory, data map[string]any, lmodVersion string) error {
	major, _, _ := strings.Cut(lmodVersion, ".")

	parse, ok := spiderParsers[major]
	if !ok {
		return fmt.Errorf("unsupported Lmod version for JSON parsing: %s", lmodVersion)
	}

	return parse(inventory, data)
}

func parseSpiderLmod7(inventory *models.Inventory, data map[string]any) error {
	for name, value := range data {
		modulefiles, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("unexpected JSON data for package: %s", name)
		}

		for path, value := range modulefiles {
			entry, ok := value.(map[string]any)
			if !ok {
				return fmt.Errorf("unexpected JSON data for modulefile: %s", path)
			}

			inventory.AddPackage(&models.Package{
				ID:          path,
				Type:        models.AsSourcedValue(models.SourceLmod, models.TypeApplication),
				Name:        models.AsSourcedValue(models.SourceLmod, name),
				Version:     sourceFromLmodString(entry, "Version"),
				Description: sourceFromLmodString(entry, "Description"),
				Modulefile:  models.AsSourcedValue(models.SourceLmod, path),
			})
		}
	}

	return nil
}

// sourceFromLmodString returns entry[key] as an Lmod-sourced value, or an unset
// value when the key is missing, empty, or not a string.
func sourceFromLmodString(entry map[string]any, key string) models.SourcedValue[string] {
	value, _ := entry[key].(string)
	if value == "" {
		return models.SourcedValue[string]{}
	}

	return models.AsSourcedValue(models.SourceLmod, value)
}
