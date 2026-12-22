// Package model holds the note schemas.
package model

import "embed"

// SchemaFiles holds common.schema.yaml and one schema per note type.
//
//go:embed *.schema.yaml
var SchemaFiles embed.FS
