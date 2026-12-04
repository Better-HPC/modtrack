package lmod

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/Better-HPC/modtrack/command"
)

// Executable discovery and version detection for the Lmod `module` and `spider` commands.
//
// Each executable is located from a caller-supplied command or install directory
// and then queried for its version, which the rest of the package uses to select
// version-specific behavior.

// moduleVersionPattern matches the version banner printed by `module`, e.g.
// "Modules based on Lua: Version 8.7.24  2023-05-04 15:12 -05:00"
var moduleVersionPattern = regexp.MustCompile(`Version\s+(\d+(?:\.\d+)+\S*)`)

// FindModule returns the path to the `module` executable named by moduleCmd.
//
// The moduleCmd value may be a file path or a command name resolved through `$PATH`.
func FindModule(moduleCmd string) (string, error) {
	if moduleCmd == "" {
		return "", errors.New("no module executable was specified")
	}

	path, err := exec.LookPath(moduleCmd)
	if err != nil {
		return "", fmt.Errorf("module executable is not an executable file: %s", moduleCmd)
	}

	return path, nil
}

// FindSpider returns the path to the `spider` executable in the Lmod install directory installDir.
func FindSpider(installDir string) (string, error) {
	if installDir == "" {
		return "", errors.New("no Lmod install directory was specified")
	}

	spiderCmd := filepath.Join(installDir, "spider")
	path, err := exec.LookPath(spiderCmd)
	if err != nil {
		return "", fmt.Errorf("Lmod install directory does not contain the executable `spider`: %s", spiderCmd)
	}

	return path, nil
}

// FetchModuleVersion returns the version reported by the `module` executable at moduleExec.
func FetchModuleVersion(ctx context.Context, moduleExec string) (string, error) {
	stdout, stderr, err := command.Run(ctx, moduleExec, "--version")
	if err != nil {
		return "", err
	}

	// `module` prints its version banner to stderr, but check both streams just in case
	output := append(stderr, stdout...)
	match := moduleVersionPattern.FindSubmatch(output)
	if match == nil {
		details := bytes.TrimSpace(output)
		return "", fmt.Errorf("could not parse module version from output: %q", details)
	}

	return string(match[1]), nil
}

// FetchSpiderVersion returns the version reported by the `spider` executable at spiderExec.
func FetchSpiderVersion(ctx context.Context, spiderExec string) (string, error) {
	stdout, stderr, err := command.Run(ctx, spiderExec, "--version")
	if err != nil {
		return "", err
	}

	// `spider` prints a bare version number.
	// Prefer stdout, but fall back to stderr.
	version := string(bytes.TrimSpace(stdout))
	if version == "" {
		version = string(bytes.TrimSpace(stderr))
	}

	if version == "" {
		return "", errors.New("spider did not report a version")
	}

	return version, nil
}
