package shell

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

func Run(command string, args ...string) ([]byte, []byte, error) {
	cmd := exec.Command(command, args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		return stdout.Bytes(), stderr.Bytes(), nil
	}

	// Format values for error reporting
	name := filepath.Base(command)
	executed := strings.Join(append([]string{name}, args...), " ")
	details := strings.TrimSpace(stderr.String())

	err = fmt.Errorf("Command `%s` failed (%w): %s", executed, err, details)
	return stdout.Bytes(), stderr.Bytes(), err
}
