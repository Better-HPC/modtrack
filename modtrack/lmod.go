package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

const lmodExecVar = "LMOD_CMD"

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

	return exec.LookPath(command)
}

func getLmodVersion(lmodPath string) (string, error) {
	output, err := execLmod(lmodPath, "--version")
	if err != nil {
		return "", err
	}

	match := lmodVersionPattern.FindSubmatch(output)
	if match == nil {
		return "", fmt.Errorf("could not parse Lmod version from output: %q", output)
	}

	return string(match[1]), nil
}
