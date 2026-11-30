package lmod

import (
	"fmt"
	"strings"

	"github.com/Better-HPC/modtrack/models"
)

// Type for functions used to convert lmod JSON output into an Inventory structure.
type spiderParser func(data map[string]any) (models.Inventory, error)

// Parsers keyed by Lmod major version.
var spiderParsers = map[string]spiderParser{
	"7": parseSpiderLmod7,
	"8": parseSpiderLmod7,
	"9": parseSpiderLmod7,
}

func ParseLmodInventory(data map[string]any, lmodVersion string) (models.Inventory, error) {
	major, _, _ := strings.Cut(lmodVersion, ".")

	parse, ok := spiderParsers[major]
	if !ok {
		return models.Inventory{}, fmt.Errorf("Unsupported Lmod version for JSON parsing: %s", lmodVersion)
	}

	return parse(data)
}

func parseSpiderLmod7(data map[string]any) (models.Inventory, error) {
	var inventory models.Inventory

	for name, value := range data {
		modulefiles, ok := value.(map[string]any)
		if !ok {
			return models.Inventory{}, fmt.Errorf("unexpected JSON data for package: %s", name)
		}

		for path, value := range modulefiles {
			entry, ok := value.(map[string]any)
			if !ok {
				return models.Inventory{}, fmt.Errorf("unexpected JSON data for modulefile: %s", path)
			}

			inventory.AddPackage(&models.Package{
				ID:          path,
				Name:        name,
				Version:     stringField(entry, "Version"),
				Description: stringField(entry, "Description"),
			})
		}
	}

	return inventory, nil
}

// stringField returns entry[key] if it is a string, and an empty string otherwise.
func stringField(entry map[string]any, key string) string {
	value, _ := entry[key].(string)
	return value
}
