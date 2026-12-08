package sbom

import (
	"fmt"
	"io"
	"os"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/google/uuid"
)

// Build converts an inventory into a CycloneDX BOM.
//
// The inventory is assumed to be valid. Callers should check it with
// `Inventory.Validate` first, otherwise the SBOM may contain unsupported
// component types.
func Build(inventory *Inventory) *cdx.BOM {
	components := inventory.SortedComponents()

	bom := cdx.NewBOM()
	bom.SerialNumber = "urn:uuid:" + uuid.NewString()
	bom.Metadata = inventory.Metadata()
	bom.Components = &components

	return bom
}

// Write encodes bom as pretty-printed JSON to stdout and/or the file at path.
//
// An empty path disables file output.
func Write(bom *cdx.BOM, stdout bool, path string) error {
	if stdout {
		if err := encode(bom, os.Stdout); err != nil {
			return fmt.Errorf("could not write SBOM to stdout: %w", err)
		}
	}

	if path == "" {
		return nil
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("could not create SBOM file: %w", err)
	}

	if err := encode(bom, file); err != nil {
		_ = file.Close()
		return fmt.Errorf("could not write SBOM to %s: %w", path, err)
	}

	return file.Close()
}

func encode(bom *cdx.BOM, writer io.Writer) error {
	encoder := cdx.NewBOMEncoder(writer, cdx.BOMFileFormatJSON)
	encoder.SetPretty(true)
	return encoder.Encode(bom)
}
