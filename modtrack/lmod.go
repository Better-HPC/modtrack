package main

import (
	"errors"
	"os"
	"os/exec"
)

const lmodExecVar = "LMOD_CMD"

func findLmod() (string, error) {
	command := os.Getenv(lmodExecVar)
	if command == "" {
		return "", errors.New("$LMOD_CMD is not set")
	}

	return exec.LookPath(command)
}
