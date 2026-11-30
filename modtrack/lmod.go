package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const lmodExecVar = "LMOD_CMD"
const lmodDirVar = "LMOD_DIR"

// Matches the Lmod version banner, e.g.
// "Modules based on Lua: Version 8.7.24  2023-05-04 15:12 -05:00"
var lmodVersionPattern = regexp.MustCompile(`Version\s+(\d+(?:\.\d+)+\S*)`)

func execLmod(lmodPath string, args ...string) ([]byte, error) {
	cmd := exec.Command(lmodPath, args...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		command := strings.Join(args, " ")
		details := bytes.TrimSpace(output)
		return output, fmt.Errorf("lmod %s failed (%w): %s", command, err, details)
	}

	return output, nil
}

func findLmod() (string, error) {
	command := os.Getenv(lmodExecVar)
	if command == "" {
		return "", errors.New("$LMOD_CMD is not set")
	}

	path, err := exec.LookPath(command)
	if err != nil {
		return "", fmt.Errorf("$LMOD_CMD is not an executable file: %s", command)
	}

	return path, nil
}

func findSpider() (string, error) {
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

func getLmodVersion(lmodPath string) (string, error) {
	output, err := execLmod(lmodPath, "--version")
	if err != nil {
		return "", err
	}

	match := lmodVersionPattern.FindSubmatch(output)
	if match == nil {
		details := bytes.TrimSpace(output)
		return "", fmt.Errorf("could not parse Lmod version from output: %s", details)
	}

	return string(match[1]), nil
}
