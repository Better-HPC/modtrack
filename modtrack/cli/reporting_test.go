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
		captureOutput(t)
		ConfigureOutput(false)
		assert.Equal(t, io.Discard, success.Writer, "success writer was enabled")
	})

	t.Run("successive configure calls update state correctly", func(t *testing.T) {
		successOut, _ := captureOutput(t)

		ConfigureOutput(true)
		assert.Same(t, successOut, success.Writer, "success writer was disabled when verbose is true")

		ConfigureOutput(false)
		assert.Equal(t, io.Discard, success.Writer, "success writer was enabled when verbose is false")

		ConfigureOutput(false)
		assert.Equal(t, io.Discard, success.Writer, "success writer was re-enabled by a repeated false call")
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

// Unit tests for the `ReportSuccess` function output routing.
func TestReportSuccess(t *testing.T) {
	tests := []struct {
		name       string // subtest description
		verbose    bool   // whether verbose output is enabled
		wantOutput bool   // whether a success message is expected
	}{
		{"writes a message when verbose is enabled", true, true},
		{"writes nothing when verbose is disabled", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			successOut, failureOut := captureOutput(t)
			ConfigureOutput(tt.verbose)

			ReportSuccess("found modules")

			if tt.wantOutput {
				assert.NotEmpty(t, successOut.String())
			} else {
				assert.Empty(t, successOut.String())
			}
			assert.Empty(t, failureOut.String(), "success message leaked to the failure stream")
		})
	}
}

// Unit tests for the `ReportSuccess` function message formatting.
func TestReportSuccessFormatting(t *testing.T) {
	tests := []struct {
		name   string // subtest description
		format string // format string passed to ReportSuccess
		args   []any  // format arguments passed to ReportSuccess
		want   string // substring expected in the success output
	}{
		{"writes a message without arguments", "found modules", nil, "found modules"},
		{"interpolates arguments into the message", "found %d modules in %s", []any{3, "/opt"}, "found 3 modules in /opt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			successOut, _ := captureOutput(t)
			ConfigureOutput(true)

			ReportSuccess(tt.format, tt.args...)

			assert.Contains(t, successOut.String(), tt.want)
		})
	}
}

// Unit tests for the `ReportFailure` function output routing.
func TestReportFailure(t *testing.T) {
	tests := []struct {
		name    string // subtest description
		verbose bool   // whether verbose output is enabled
	}{
		{"writes the error when verbose is enabled", true},
		{"writes the error when verbose is disabled", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			successOut, failureOut := captureOutput(t)
			ConfigureOutput(tt.verbose)

			ReportFailure(errors.New("boom"))

			assert.NotEmpty(t, failureOut.String())
			assert.Empty(t, successOut.String(), "failure message leaked to the success stream")
		})
	}
}

// Unit tests for the `ReportFailure` function message formatting.
func TestReportFailureFormatting(t *testing.T) {
	tests := []struct {
		name string // subtest description
		err  error  // error passed to ReportFailure
		want string // substring expected in the failure output
	}{
		{"prefixes the message with the error label", errors.New("foobar"), "error:"},
		{"includes the error message", errors.New("foobar"), "foobar"},
		{"includes the full text of wrapped errors", errors.Join(errors.New("outer"), errors.New("inner")), "inner"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, failureOut := captureOutput(t)
			ConfigureOutput(true)

			ReportFailure(tt.err)

			assert.Contains(t, failureOut.String(), tt.want)
		})
	}
}
