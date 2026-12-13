package command

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRun tests the Run function.
func TestRun(t *testing.T) {
	ctx := context.Background()

	t.Run("Verify stdout and stderr are returned on success", func(t *testing.T) {
		stdout, stderr, err := Run(ctx, "sh", "-c", "echo out; echo err >&2")

		require.NoError(t, err)
		assert.Equal(t, "out", string(stdout))
		assert.Equal(t, "err", string(stderr))
	})

	t.Run("Verify whitespace is trimmed from stdout", func(t *testing.T) {
		stdout, _, err := Run(ctx, "sh", "-c", `printf '\n  out  \n\n'`)

		require.NoError(t, err)
		assert.Equal(t, "out", string(stdout))
	})

	t.Run("Verify whitespace is trimmed from stderr", func(t *testing.T) {
		_, stderr, err := Run(ctx, "sh", "-c", `printf '\n  err  \n\n' >&2`)

		require.NoError(t, err)
		assert.Equal(t, "err", string(stderr))
	})

	t.Run("Verify stdout and stderr are returned on a non-zero exit code", func(t *testing.T) {
		stdout, stderr, err := Run(ctx, "sh", "-c", "echo out; echo err >&2; exit 3")

		// Output must still be returned when the command fails
		require.Error(t, err)
		assert.Equal(t, "out", string(stdout))
		assert.Equal(t, "err", string(stderr))

		// Callers should be able to inspect the exit code through the wrapped error
		var exitErr *exec.ExitError
		require.ErrorAs(t, err, &exitErr, "the original exit error was not wrapped")
		assert.Equal(t, 3, exitErr.ExitCode())
	})

	t.Run("Verify arguments are passed without shell expansion", func(t *testing.T) {
		// A shell would expand `$HOME` and `*`, so seeing them verbatim proves none was used
		stdout, _, err := Run(ctx, "echo", "$HOME", "*", "a b")

		require.NoError(t, err)
		assert.Equal(t, "$HOME * a b", string(stdout))
	})

	t.Run("Verify errors report the command base name", func(t *testing.T) {
		// Resolve the absolute path so the command is invoked by full path rather than by name
		path, err := exec.LookPath("sh")
		require.NoError(t, err)

		_, _, err = Run(ctx, path, "-c", "exit 1")

		// The error should show the base name ("sh"), not the directory it was run from
		assert.ErrorContains(t, err, "`sh -c exit 1`")
		assert.NotContains(t, err.Error(), path)
	})

	t.Run("Verify an error is returned when the command cannot be found", func(t *testing.T) {
		stdout, stderr, err := Run(ctx, "/nonexistent/modtrack-test-command")

		// Only the base name is reported, and nothing runs so there is no output
		assert.ErrorContains(t, err, "`modtrack-test-command`")
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
	})

	t.Run("Verify context errors are wrapped on context expiration", func(t *testing.T) {
		// The timeout is much shorter than the command's runtime, so it must fire mid-run
		ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		defer cancel()

		start := time.Now()
		_, _, err := Run(ctx, "sleep", "30")

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.ErrorContains(t, err, "was interrupted")

		// The generous bound avoids flakiness while still failing if Run waits for `sleep` to finish
		assert.Less(t, time.Since(start), 10*time.Second, "the command was not killed on cancellation")
	})
}
