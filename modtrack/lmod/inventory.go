package lmod

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Better-HPC/modtrack/models"
	"github.com/Better-HPC/modtrack/shell"
)

// Type for functions used to populate an Inventory from lmod JSON output.
type spiderParser func(inventory *models.Inventory, data map[string]any) error

// Parsers keyed by Lmod major version.
var spiderParsers = map[string]spiderParser{
	"7": parseSpiderLmod7,
	"8": parseSpiderLmod7,
	"9": parseSpiderLmod7,
}

func GetLmodPackages(spiderPath string, modulePath []string) (map[string]any, error) {
	if len(modulePath) == 0 {
		return nil, errors.New("no module paths provided to scan.")
	}

	stdout, _, err := shell.Run(spiderPath, "-o", "spider-json", strings.Join(modulePath, ":"))
	if err != nil {
		return nil, err
	}

	var data map[string]any
	if err := json.Unmarshal(stdout, &data); err != nil {
		return nil, fmt.Errorf("could not parse spider JSON output: %w", err)
	}

	return data, nil
}

// ParseLmodInventory adds the components described by spider JSON data to inventory.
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

			component := &models.Component{
				BOMRef:      path,
				Type:        models.AsSourcedValue(models.SourceLmod, models.TypeApplication),
				Name:        models.AsSourcedValue(models.SourceLmod, name),
				Version:     sourceFromLmodString(entry, "Version"),
				Description: sourceFromLmodString(entry, "Description"),
			}

			component.SetProperty("Module", models.AsSourcedValue(models.SourceLmod, path))

			inventory.AddComponent(component)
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
