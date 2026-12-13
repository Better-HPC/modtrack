package cli

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/pterm/pterm"
	"github.com/stretchr/testify/assert"
)

// captureOutput redirects success and failure outputs into buffers.
//
// This helper captures values sent to the success and failure output streams,
// and restores the stream states a test finishes.
func captureOutput(t *testing.T) (successOut, failureOut *bytes.Buffer) {
	t.Helper()

	successOut, failureOut = &bytes.Buffer{}, &bytes.Buffer{}
	origSuccess, origFailure := success.Writer, failure.Writer
	success.Writer, failure.Writer = successOut, failureOut
	pterm.DisableStyling()

	t.Cleanup(func() {
		success.Writer, failure.Writer = origSuccess, origFailure
		pterm.EnableStyling()
	})

	return successOut, failureOut
}

// TestConfigureOutput tests the ConfigureOutput function.
func TestConfigureOutput(t *testing.T) {
	t.Run("Verify success messages are enabled when verbose is true", func(t *testing.T) {
		ConfigureOutput(true)
		assert.Same(t, outputStream, success.Writer, "success writer was disabled")
	})

	t.Run("Verify success messages are discarded when verbose is false", func(t *testing.T) {
		ConfigureOutput(false)
		assert.Equal(t, io.Discard, success.Writer, "success writer was enabled")
	})

	t.Run("Verify successive calls update the success writer state", func(t *testing.T) {
		ConfigureOutput(true)
		assert.Same(t, outputStream, success.Writer, "success writer was disabled when verbose is true")

		ConfigureOutput(false)
		assert.Equal(t, io.Discard, success.Writer, "success writer was enabled when verbose is false")

		ConfigureOutput(true)
		assert.Equal(t, outputStream, success.Writer, "success writer was re-enabled by a repeated false call")
	})

	t.Run("Verify failure messages are enabled when verbose is true", func(t *testing.T) {
		ConfigureOutput(true)
		assert.Same(t, outputStream, failure.Writer, "failure writer was disabled")
	})

	t.Run("Verify failure messages are enabled when verbose is false", func(t *testing.T) {
		ConfigureOutput(false)
		assert.Same(t, outputStream, failure.Writer, "failure writer was disabled")
	})
}

// TestReportSuccess tests the ReportSuccess function.
func TestReportSuccess(t *testing.T) {
	t.Run("Verify success messages are written when verbose is enabled", func(t *testing.T) {
		ConfigureOutput(true)
		successOut, failureOut := captureOutput(t)

		ReportSuccess("This is a success message.")

		assert.Contains(t, successOut.String(), "This is a success message.")
		assert.Empty(t, failureOut.String(), "success message leaked to the failure stream")
	})

	t.Run("Verify success messages produce no output when verbose is disabled", func(t *testing.T) {
		ConfigureOutput(false)
		successOut, failureOut := captureOutput(t)

		ReportSuccess("This is a success message.")

		assert.Contains(t, successOut.String(), "This is a success message.")
		assert.Empty(t, failureOut.String(), "success message leaked to the failure stream")
	})

	t.Run("Verify format arguments are interpolated into the message", func(t *testing.T) {
		ConfigureOutput(true)
		successOut, _ := captureOutput(t)

		ReportSuccess("found %d modules", 3)

		assert.Contains(t, successOut.String(), "found 3 modules")
	})
}

// TestReportFailure tests the ReportFailure function.
func TestReportFailure(t *testing.T) {
	t.Run("Verify errors are written when verbose is enabled", func(t *testing.T) {
		ConfigureOutput(true)
		successOut, failureOut := captureOutput(t)

		ReportFailure(errors.New("This is a failure message."))

		assert.Contains(t, failureOut.String(), "This is a failure message.")
		assert.Empty(t, successOut.String(), "failure message leaked to the success stream")
	})

	t.Run("Verify errors are written when verbose is disabled", func(t *testing.T) {
		ConfigureOutput(false)
		successOut, failureOut := captureOutput(t)

		ReportFailure(errors.New("This is a failure message."))

		assert.Contains(t, failureOut.String(), "This is a failure message.")
		assert.Empty(t, successOut.String(), "failure message leaked to the success stream")
	})

	t.Run("Verify failure messages are prefixed with the error label", func(t *testing.T) {
		ConfigureOutput(true)
		_, failureOut := captureOutput(t)

		ReportFailure(errors.New("foobar"))

		assert.Contains(t, failureOut.String(), "error:")
	})

	t.Run("Verify the full text of wrapped errors is included", func(t *testing.T) {
		ConfigureOutput(true)
		_, failureOut := captureOutput(t)

		ReportFailure(errors.Join(errors.New("outer"), errors.New("inner")))

		assert.Contains(t, failureOut.String(), "outer")
		assert.Contains(t, failureOut.String(), "inner")
	})
}
