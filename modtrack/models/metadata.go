package models

import "time"

// Tool describes a tool that contributed to producing an inventory.
type Tool struct {
	Name    string
	Version string
}

// Metadata describes the provenance of an inventory.
//
// It mirrors the CycloneDX `metadata` section. Values with no native
// CycloneDX field are carried in Properties.
type Metadata struct {
	Timestamp  time.Time
	Tools      []Tool
	Properties map[string]string
}
