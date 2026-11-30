package lmod

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Environmental variables pointing to installed LMOD binaries
const lmodCmdVar = "LMOD_CMD"
const lmodDirVar = "LMOD_DIR"

// Matches the Lmod version banner, e.g.
// "Modules based on Lua: Version 8.7.24  2023-05-04 15:12 -05:00"
var lmodVersionPattern = regexp.MustCompile(`Version\s+(\d+(?:\.\d+)+\S*)`)

func FindLmod() (string, error) {
	command := os.Getenv(lmodCmdVar)
	if command == "" {
		return "", errors.New("$LMOD_CMD is not set")
	}

	path, err := exec.LookPath(command)
	if err != nil {
		return "", fmt.Errorf("$LMOD_CMD is not an executable file: %s", command)
	}

	return path, nil
}

func FindSpider() (string, error) {
	lmodDir := os.Getenv(lmodDirVar)
	if lmodDir == "" {
		return "", errors.New("$LMOD_DIR is not set")
	}

	command := filepath.Join(lmodDir, "spider")
	path, err := exec.LookPath(command)
	if err != nil {
		return "", fmt.Errorf("$LMOD_DIR does not contain the executable `spider`: %s", command)
	}

	return path, nil
}

func GetLmodVersion(lmodPath string) (string, error) {
	cmd := exec.Command(lmodPath, "--version")

	output, err := cmd.CombinedOutput()
	if err != nil {
		details := bytes.TrimSpace(output)
		return "", fmt.Errorf("Command `lmod --version` failed (%w): %s", err, details)
	}

	match := lmodVersionPattern.FindSubmatch(output)
	if match == nil {
		details := bytes.TrimSpace(output)
		return "", fmt.Errorf("could not parse Lmod version from output: %s", details)
	}

	return string(match[1]), nil
}

func GetLmodPackages(spiderPath string, modulePath []string) (map[string]any, error) {
	if len(modulePath) == 0 {
		return nil, errors.New("no module paths provided to scan.")
	}

	cmd := exec.Command(spiderPath, "-o", "spider-json", strings.Join(modulePath, ":"))
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Command `spider -o spider-json` failed (%w)", err)
	}

	var data map[string]any
	if err := json.Unmarshal(output, &data); err != nil {
		return nil, fmt.Errorf("could not parse spider JSON output: %w", err)
	}

	return data, nil
}
