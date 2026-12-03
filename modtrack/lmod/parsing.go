package lmod

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Better-HPC/modtrack/command"
	"github.com/Better-HPC/modtrack/models"
)

// Retrieval and parsing of `spider` module data into inventory components.
//
// The `spider` command is run over the module paths to produce JSON, which is
// decoded and handed to a sub-parser selected based on the Lmod major version.
// To support a new Lmod version, add a parser and register it in spiderParsers.

// spiderParser populates an Inventory from the `spider` command's JSON output.
type spiderParser func(inventory *models.Inventory, data map[string]any) error

// spiderParsers maps Lmod major versions to the parser for their JSON output.
var spiderParsers = map[string]spiderParser{
	"7": parseSpiderV7,
	"8": parseSpiderV7,
	"9": parseSpiderV7,
}

// FetchSpiderData runs `spider` over modulePath and returns the decoded JSON output.
func FetchSpiderData(ctx context.Context, spiderExec string, modulePath []string) (map[string]any, error) {
	if len(modulePath) == 0 {
		return nil, errors.New("no module paths provided to scan")
	}

	stdout, _, err := command.Run(ctx, spiderExec, "-o", "spider-json", strings.Join(modulePath, ":"))
	if err != nil {
		return nil, err
	}

	var data map[string]any
	if err := json.Unmarshal(stdout, &data); err != nil {
		return nil, fmt.Errorf("could not parse spider JSON output: %w", err)
	}

	return data, nil
}

// ParseInventory populates an Inventory from the JSON output of the `spider` command.
//
// The underlying parser is identified using the major component of moduleVersion,
// the Lmod version reported by `module`. An error is returned for unsupported versions.
func ParseInventory(inventory *models.Inventory, data map[string]any, moduleVersion string) error {
	major, _, _ := strings.Cut(moduleVersion, ".")

	parse, ok := spiderParsers[major]
	if !ok {
		return fmt.Errorf("unsupported Lmod version for JSON parsing: %s", moduleVersion)
	}

	return parse(inventory, data)
}

// parseSpiderV7 defines parsing logic for `spider` JSON output from Lmod version 7 and above.
//
// Parsed module data is used to populate the passed inventory object.
func parseSpiderV7(inventory *models.Inventory, data map[string]any) error {
	for name, packageData := range data {
		modulefiles, ok := packageData.(map[string]any)
		if !ok {
			return fmt.Errorf("unexpected JSON data for package: %s", name)
		}

		for path, modulefileData := range modulefiles {
			entry, ok := modulefileData.(map[string]any)
			if !ok {
				return fmt.Errorf("unexpected JSON data for modulefile: %s", path)
			}

			component := &models.Component{
				BOMRef:      path,
				Type:        models.AsSourcedValue(models.SourceLmod, models.TypeApplication),
				Name:        models.AsSourcedValue(models.SourceLmod, name),
				Version:     sourcedString(entry, "Version"),
				Description: sourcedString(entry, "Description"),
			}

			component.SetProperty("Module", models.AsSourcedValue(models.SourceLmod, path))

			inventory.AddComponent(component)
		}
	}

	return nil
}

// sourcedString is a helper function used to return entry[key] as a SourcedValue type.
//
// Returns the given value as a SourcedValue, or an unset value when the
// key is missing, empty, or not a string.
func sourcedString(entry map[string]any, key string) models.SourcedValue[string] {
	value, _ := entry[key].(string)
	if value == "" {
		return models.SourcedValue[string]{}
	}

	return models.AsSourcedValue(models.SourceLmod, value)
}
