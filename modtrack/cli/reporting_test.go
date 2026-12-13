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

// Unit tests for the `ConfigureOutput` function.
func TestConfigureOutput(t *testing.T) {
	t.Run("success messages are enabled when verbose is true", func(t *testing.T) {
		successOut, _ := captureOutput(t)
		ConfigureOutput(true)
		assert.Same(t, successOut, success.Writer, "success writer was disabled")
	})

	t.Run("success messages are discarded when verbose is false", func(t *testing.T) {
		ConfigureOutput(false)
		assert.Equal(t, io.Discard, success.Writer, "success writer was enabled")
	})

	t.Run("failure messages are enabled when verbose is true", func(t *testing.T) {
		_, failureOut := captureOutput(t)
		ConfigureOutput(true)
		assert.Same(t, failureOut, failure.Writer, "failure writer was disabled")
	})

	t.Run("failure messages are enabled when verbose is false", func(t *testing.T) {
		_, failureOut := captureOutput(t)
		ConfigureOutput(false)
		assert.Same(t, failureOut, failure.Writer, "failure writer was disabled")
	})
}

// Unit tests for the `ReportSuccess` function.
func TestReportSuccess(t *testing.T) {
	tests := []struct {
		name    string
		verbose bool
		want    string // empty means no output is expected
	}{
		{"writes the formatted message when verbose is enabled", true, "found 3 modules"},
		{"writes nothing when verbose is disabled", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			successOut, failureOut := captureOutput(t)
			ConfigureOutput(tt.verbose)

			ReportSuccess("found %d modules", 3)

			if tt.want == "" {
				assert.Empty(t, successOut.String())
			} else {
				assert.Contains(t, successOut.String(), tt.want)
			}
			assert.Empty(t, failureOut.String(), "success message leaked to the failure stream")
		})
	}
}

// Unit tests for the `ReportFailure` function.
func TestReportFailure(t *testing.T) {
	tests := []struct {
		name    string
		verbose bool
	}{
		{"writes the error when verbose is enabled", true},
		{"writes the error when verbose is disabled", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			successOut, failureOut := captureOutput(t)
			ConfigureOutput(tt.verbose)

			ReportFailure(errors.New("boom"))

			assert.Contains(t, failureOut.String(), "error:")
			assert.Contains(t, failureOut.String(), "boom")
			assert.Empty(t, successOut.String(), "failure message leaked to the success stream")
		})
	}
}
