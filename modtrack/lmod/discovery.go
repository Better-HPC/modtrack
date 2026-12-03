package lmod

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/Better-HPC/modtrack/command"
)

// Executable discovery and version detection for the Lmod `module` and `spider` commands.
//
// Each executable is located through the environment variables Lmod provides for
// it and then queried for its version, which the rest of the package uses to
// select version-specific behavior.

// installDirEnvVar names the environment variable holding the Lmod install directory.
const installDirEnvVar = "LMOD_DIR"

// moduleCmdEnvVar names the environment variable holding the `module` executable.
const moduleCmdEnvVar = "LMOD_CMD"

// moduleVersionPattern matches the version banner printed by `module`, e.g.
// "Modules based on Lua: Version 8.7.24  2023-05-04 15:12 -05:00"
var moduleVersionPattern = regexp.MustCompile(`Version\s+(\d+(?:\.\d+)+\S*)`)

// FindModule returns the path to the `module` executable named by `$LMOD_CMD`.
func FindModule() (string, error) {
	command := os.Getenv(moduleCmdEnvVar)
	if command == "" {
		return "", errors.New("$LMOD_CMD is not set")
	}

	path, err := exec.LookPath(command)
	if err != nil {
		return "", fmt.Errorf("$LMOD_CMD is not an executable file: %s", command)
	}

	return path, nil
}

// FindSpider returns the path to the `spider` executable in the directory named by `$LMOD_DIR`.
func FindSpider() (string, error) {
	installDir := os.Getenv(installDirEnvVar)
	if installDir == "" {
		return "", errors.New("$LMOD_DIR is not set")
	}

	command := filepath.Join(installDir, "spider")
	path, err := exec.LookPath(command)
	if err != nil {
		return "", fmt.Errorf("$LMOD_DIR does not contain the executable `spider`: %s", command)
	}

	return path, nil
}

// FetchModuleVersion returns the version reported by the `module` executable at moduleExec.
func FetchModuleVersion(moduleExec string) (string, error) {
	stdout, stderr, err := command.Run(moduleExec, "--version")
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
func FetchSpiderVersion(spiderExec string) (string, error) {
	stdout, stderr, err := command.Run(spiderExec, "--version")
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
