package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// every schema file loads.
func TestLoadSchemas(t *testing.T) {
	_, err := LoadSchemas(SchemaFiles)
	require.NoError(t, err)
}

func TestSchemas_NeedAnID(t *testing.T) {
	schemas := readSchemas(t)

	ids := map[string]any{"theographic_id": []any{"rec1"}, "tipnr_id": "Lot@Gen.11.27", "wikidata": "Q1"}

	tests := map[string]struct {
		schema Schema
		ids    []string
	}{
		"person": {schemas.Person, []string{"theographic_id", "tipnr_id", "wikidata"}},
		"place":  {schemas.Place, []string{"theographic_id", "tipnr_id", "wikidata"}},
		"group":  {schemas.Group, []string{"theographic_id", "tipnr_id", "wikidata"}},
		"event":  {schemas.Event, []string{"theographic_id", "wikidata"}},
		"period": {schemas.Period, []string{"theographic_id", "wikidata"}},
	}

	for kind, test := range tests {
		note := map[string]any{"aliases": []any{"Lot"}, "instance_of": kind, "sources": []any{"TIPNR"}}
		if kind == "event" {
			note["verses"] = []any{"[[genesis-11#^v27]]"}
		}

		require.ErrorContains(t, test.schema.compiled.Validate(note), "missing property 'theographic_id'", kind)

		for _, id := range test.ids {
			note[id] = ids[id]
			require.NoError(t, test.schema.compiled.Validate(note), "%s: %s", kind, id)
			delete(note, id)
		}
	}
}
