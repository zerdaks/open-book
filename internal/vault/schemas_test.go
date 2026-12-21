package vault

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mustSchemaDocs reads every schema file.
func mustSchemaDocs(t *testing.T) map[string]map[string]any {
	t.Helper()

	docs, err := schemaDocs()
	require.NoError(t, err)

	return docs
}

// decode reads a YAML value as a note's front matter holds it.
func decode(t *testing.T, value string) any {
	t.Helper()

	n, err := ParseNote("people/value.md", []byte("---\nvalue: "+value+"\n---\n"))
	require.NoError(t, err)

	return n.Properties["value"]
}

// each value type of common.schema.yaml takes its form and refuses others,
// given as yaml/v3 decodes a note.
func TestCommonSchema(t *testing.T) {
	tests := []struct {
		def  string
		pass []string
		fail []string
	}{
		{"item", []string{`"[[terah]]"`, `"[[haran-city|Haran]]"`}, []string{`terah`, `"[[terah]] and [[sarah]]"`, `""`, `["[[terah]]"]`}},
		{"items", []string{`["[[terah]]", "[[sarah]]"]`}, []string{`[]`, `"[[terah]]"`, `[terah]`}},
		{"time", []string{`-2166`, `0`}, []string{`-2166.5`, `"-2166"`, `[]`}},
		{"globe-coordinate", []string{`[36.8667, 39.0333]`, `[32, 44]`, `[]`}, []string{`[36.8667]`, `[91, 0]`, `[0, 181]`, `[1, 2, 3]`, `["a", "b"]`, `36.8667`}},
		{"string", []string{`Theographic Bible Metadata`}, []string{`""`, `3`, `[a]`}},
		{"strings", []string{`[region, city]`}, []string{`[]`, `[""]`, `region`}},
		{"item-id", []string{`Q9181`}, []string{`9181`, `P22`, `""`}},
		{"count", []string{`1`, `277`}, []string{`0`, `-3`, `many`, `1.5`}},
		{"confidence", []string{`0`, `1000`}, []string{`-1`, `1001`, `high`}},
		{"certainty", []string{`probable`, `possible`}, []string{`likely`, `""`}},
	}

	for _, tt := range tests {
		t.Run(tt.def, func(t *testing.T) {
			s, err := compileSchema("common.schema.yaml#/$defs/" + tt.def)
			require.NoError(t, err)

			for _, v := range tt.pass {
				require.NoError(t, s.Validate(decode(t, v)), v)
			}

			for _, v := range tt.fail {
				assert.Error(t, s.Validate(decode(t, v)), v)
			}
		})
	}
}

// noteTypeSchemas lists the schema file of each note type.
func noteTypeSchemas() []string {
	files := make([]string, 0, len(allTypes))
	for _, t := range allTypes {
		files = append(files, t+".schema.yaml")
	}

	return files
}

// every note type's schema compiles, refuses properties it does not list, and
// fixes instance_of to its type.
func TestTypeSchemas_Compile(t *testing.T) {
	for _, file := range noteTypeSchemas() {
		t.Run(file, func(t *testing.T) {
			s, err := compileSchema(file)
			require.NoError(t, err)

			doc := mustSchemaDocs(t)[file]

			assert.Equal(t, false, doc["additionalProperties"])
			require.Error(t, s.Validate(map[string]any{"aliases": []any{"A"}, "unknown": "x"}))

			properties, _ := doc["properties"].(map[string]any)
			if instanceOf, ok := properties["instance_of"].(map[string]any); ok {
				assert.Equal(t, strings.TrimSuffix(file, ".schema.yaml"), instanceOf["const"])
			}
		})
	}
}

// a property means the same in every schema that has it, its Wikidata ID is a
// property ID, and no derived name is also a property. instance_of differs only
// in its const.
func TestTypeSchemas_Agree(t *testing.T) {
	docs := mustSchemaDocs(t)
	seen := map[string]map[string]any{}
	derived := map[string]bool{}

	for _, file := range noteTypeSchemas() {
		properties, ok := docs[file]["properties"].(map[string]any)
		require.True(t, ok, file)

		for name, def := range properties {
			d, ok := def.(map[string]any)
			require.True(t, ok, "%s: %s", file, name)

			if id, ok := d["x-wikidata"]; ok {
				s, _ := id.(string)
				assert.Regexp(t, `^P[0-9]+$`, s, "%s: %s", file, name)
			}

			if names, ok := d["x-derived"].([]any); ok {
				for _, n := range names {
					s, _ := n.(string)
					derived[s] = true
				}
			}

			if name == "instance_of" {
				d = withoutKey(d, "const")
			}

			if first, ok := seen[name]; ok {
				assert.Equal(t, first, d, "%s: %s", file, name)
			} else {
				seen[name] = d
			}
		}
	}

	for name := range derived {
		assert.NotContains(t, seen, name, "derived name %q is also a property", name)
	}
}

// withoutKey copies a map without one key.
func withoutKey(m map[string]any, key string) map[string]any {
	c := make(map[string]any, len(m))
	for k, v := range m {
		if k != key {
			c[k] = v
		}
	}

	return c
}
