// Package command provides external command execution and output capture.
//
// Commands are run directly and not through a shell, so arguments are passed
// verbatim with no expansion or quoting. Output is captured in memory and
// returned to the caller, along with a descriptive error when a command fails.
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
//
// If the command fails to start or exits with a non-zero status, the captured
// output is still returned alongside an error. The error includes the base name
// of the command, its arguments, and the trimmed stderr text. If ctx is canceled
// before the command exits, the command is killed and the error wraps ctx.Err().
func Run(ctx context.Context, command string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, command, args...)

	// How long to wait after a command is canceled before force it to terminate
	cmd.WaitDelay = time.Second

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
	if ctx.Err() != nil {
		return stdout.Bytes(), stderr.Bytes(), fmt.Errorf("command `%s` was interrupted: %w", executed, ctx.Err())
	}

	details := strings.TrimSpace(stderr.String())

	err = fmt.Errorf("command `%s` failed (%w): %s", executed, err, details)
	return stdout.Bytes(), stderr.Bytes(), err
}
