// Package command provides external command execution and output capture.
//
// Commands are run directly without going through a shell, so arguments are
// passed no expansion or quoting. Output is captured and returned to the caller
// along a descriptive error when a command fails.
package command

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Run executes command with args and returns its captured stdout and stderr, in that order.
func Run(ctx context.Context, command string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, command, args...)

	// How long to wait after a command is canceled before force it to terminate
	cmd.WaitDelay = time.Second

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err := cmd.Run()

	stdout := bytes.TrimSpace(stdoutBuf.Bytes())
	stderr := bytes.TrimSpace(stderrBuf.Bytes())
	if err == nil {
		return stdout, stderr, nil
	}

	// Format values for error reporting
	name := filepath.Base(command)
	executed := strings.Join(append([]string{name}, args...), " ")
	if ctx.Err() != nil {
		return stdout, stderr, fmt.Errorf("command `%s` was interrupted: %w", executed, ctx.Err())
	}

	err = fmt.Errorf("command `%s` failed (%w): %s", executed, err, stderr)
	return stdout, stderr, err
}
