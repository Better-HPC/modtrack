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
	"syscall"
	"time"
)

// gracePeriod is how long a canceled command has to exit after SIGTERM before it is killed.
const gracePeriod = 5 * time.Second

// Run executes command with args and returns its captured stdout and stderr, in that order.
//
// If the command fails to start or exits with a non-zero status, the captured
// output is still returned alongside an error. The error includes the base name
// of the command, its arguments, and the trimmed stderr text.
func Run(ctx context.Context, command string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, command, args...)

	// Give the command a chance to clean up before falling back to SIGKILL
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = gracePeriod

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

	// Report cancellation directly, since the exit status is just the termination signal
	if ctx.Err() != nil {
		err = fmt.Errorf("command `%s` was interrupted: %w", executed, context.Cause(ctx))
		return stdout.Bytes(), stderr.Bytes(), err
	}

	err = fmt.Errorf("command `%s` failed (%w): %s", executed, err, details)
	return stdout.Bytes(), stderr.Bytes(), err
}
