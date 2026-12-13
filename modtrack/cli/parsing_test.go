package cli

import (
	"os"
	"slices"
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// minimalArgs is the smallest set of CLI arguments passing validation.
var minimalArgs = []string{"--stdout", "--lmod-cmd=module", "--lmod-dir=/opt/lmod"}

// withArgs returns minimalArgs arguments followed by extra CLI arguments.
func withArgs(extra ...string) []string {
	return append(slices.Clone(minimalArgs), extra...)
}

// clearEnv removes the environment variables Kong uses as flag fallbacks.
//
// Setting each variable first registers a cleanup that restores the original
// value, so the unset below is undone when the test finishes.
func clearEnv(t *testing.T) {
	t.Helper()

	for _, key := range []string{"LMOD_CMD", "LMOD_DIR", "MODULEPATH"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("could not unset %s: %v", key, err)
		}
	}
}

// TestOptionsValidate tests the Options.Validate method.
func TestOptionsValidate(t *testing.T) {
	tests := []struct {
		name    string  // subtest description
		options Options // options passed to Validate
		wantErr string  // substring expected in the error; empty means no error
	}{
		{"Verify stdout is accepted as a standalone destination", Options{Stdout: true, LmodCmd: "module", LmodDir: "/opt/lmod"}, ""},
		{"Verify a file is accepted as a standalone destination", Options{Output: "sbom.json", LmodCmd: "module", LmodDir: "/opt/lmod"}, ""},
		{"Verify stdout and a file are accepted as dual destinations", Options{Stdout: true, Output: "sbom.json", LmodCmd: "module", LmodDir: "/opt/lmod"}, ""},
		{"Verify a missing output destination is rejected", Options{LmodCmd: "module", LmodDir: "/opt/lmod"}, "--stdout"},
		{"Verify a missing module executable is rejected", Options{Stdout: true, LmodDir: "/opt/lmod"}, "--lmod-cmd"},
		{"Verify a missing Lmod directory is rejected", Options{Stdout: true, LmodCmd: "module"}, "--lmod-dir"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.options.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}

// TestOptionsParseMetadata tests the Options.parseMetadata method.
func TestOptionsParseMetadata(t *testing.T) {
	t.Run("Verify empty options produce empty metadata", func(t *testing.T) {
		options := Options{}

		metadata, err := options.parseMetadata()

		require.NoError(t, err)
		assert.Equal(t, &cdx.Metadata{}, metadata)
	})

	t.Run("Verify CLI flags map to their metadata fields", func(t *testing.T) {
		tests := []struct {
			name      string                   // CLI flag under test, without leading dashes
			options   Options                  // CLI values with only the flag's value set
			populated func(*cdx.Metadata) bool // function to determine whether the matching metadata field was set
		}{
			{"lifecycles", Options{Lifecycles: `[{"phase":"operations"}]`}, func(m *cdx.Metadata) bool { return m.Lifecycles != nil }},
			{"authors", Options{Authors: `[{"name":"Jane Doe"}]`}, func(m *cdx.Metadata) bool { return m.Authors != nil }},
			{"component", Options{Component: `{"type":"application","name":"cluster"}`}, func(m *cdx.Metadata) bool { return m.Component != nil }},
			{"supplier", Options{Supplier: `{"name":"Acme"}`}, func(m *cdx.Metadata) bool { return m.Supplier != nil }},
			{"licenses", Options{Licenses: `[{"license":{"name":"MIT"}}]`}, func(m *cdx.Metadata) bool { return m.Licenses != nil }},
			{"properties", Options{Properties: `[{"name":"site","value":"hpc"}]`}, func(m *cdx.Metadata) bool { return m.Properties != nil }},
			{"distribution-constraints", Options{DistributionConstraints: `{"tlp":"RED"}`}, func(m *cdx.Metadata) bool { return m.DistributionConstraints != nil }},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				metadata, err := tt.options.parseMetadata()

				require.NoError(t, err)
				assert.True(t, tt.populated(metadata), "--%s did not populate its metadata field", tt.name)
			})
		}
	})

	t.Run("Verify several metadata fields are populated together", func(t *testing.T) {
		options := Options{
			Authors:    `[{"name":"Jane Doe"}]`,
			Properties: `[{"name":"site","value":"hpc"}]`,
		}

		metadata, err := options.parseMetadata()

		require.NoError(t, err)
		assert.NotNil(t, metadata.Authors)
		assert.NotNil(t, metadata.Properties)
	})

	t.Run("Verify invalid JSON errors name the offending flag", func(t *testing.T) {
		options := Options{Authors: "not json"}

		_, err := options.parseMetadata()

		assert.ErrorContains(t, err, "--authors")
	})
}

// TestParseArgs tests the ParseArgs function.
func TestParseArgs(t *testing.T) {
	// Isolate test cases from the runtime environment
	clearEnv(t)

	t.Run("Verify parsed CLI arguments are returned on success", func(t *testing.T) {
		options, err := ParseArgs(CreateParser(), minimalArgs)

		require.NoError(t, err)
		assert.True(t, options.Stdout)
		assert.Equal(t, "module", options.LmodCmd)
		assert.NotNil(t, options.CdxMetadata)
	})

	t.Run("Verify parsed arguments are validated", func(t *testing.T) {
		// Calling with no arguments fails validation since no output destination is given
		_, err := ParseArgs(CreateParser(), []string{})

		assert.ErrorContains(t, err, "--stdout")
	})

	t.Run("Verify valid JSON metadata is decoded", func(t *testing.T) {
		options, err := ParseArgs(CreateParser(), withArgs(`--authors=[{"name":"Jane Doe"}]`))

		require.NoError(t, err)
		require.NotNil(t, options.CdxMetadata)
		assert.NotNil(t, options.CdxMetadata.Authors)
	})

	t.Run("Verify invalid metadata produces no parsed arguments", func(t *testing.T) {
		options, err := ParseArgs(CreateParser(), withArgs("--authors=not-json"))

		assert.Error(t, err)
		assert.Equal(t, Options{}, options)
	})

	t.Run("Verify the module path is split on colons", func(t *testing.T) {
		options, err := ParseArgs(CreateParser(), withArgs("--module-path=/a:/b"))

		require.NoError(t, err)
		assert.Equal(t, []string{"/a", "/b"}, options.ModulePath)
	})
}

// TestCreateParser tests the CreateParser function.
func TestCreateParser(t *testing.T) {
	t.Run("Verify the parser builds without panicking", func(t *testing.T) {
		assert.NotPanics(t, func() { CreateParser() })
	})
}
