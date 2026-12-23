// Package model holds the note schemas and the structs that notes load into.
package model

import "embed"

// SchemaFiles holds common.schema.yaml and one schema per note type.
//
//go:embed *.schema.yaml
var SchemaFiles embed.FS
