package vault

import (
	"fmt"
	"maps"
	"slices"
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

// each value type takes its form and refuses others.
func TestCommonSchema(t *testing.T) {
	tests := []struct {
		def  string
		pass []string
		fail []string
	}{
		{"item", []string{`"[[terah]]"`, `"[[haran-city|Haran]]"`}, []string{`terah`, `"[[terah]] and [[sarah]]"`, `""`, `["[[terah]]"]`}},
		{"items", []string{`["[[terah]]", "[[sarah]]"]`}, []string{`[]`, `"[[terah]]"`, `[terah]`}},
		{"time", []string{`-2166`, `1`}, []string{`0`, `-2166.5`, `"-2166"`, `[]`}},
		{"outline", []string{`["[[a]]", "[[b]]", "[[c]]"]`}, []string{`["[[a]]", "[[b]]"]`, `["a", "b", "c"]`}},
		{"globe-coordinate", []string{`[36.8667, 39.0333]`, `[32, 44]`, `[]`}, []string{`[36.8667]`, `[91, 0]`, `[0, 181]`, `[1, 2, 3]`, `["a", "b"]`, `36.8667`}},
		{"string", []string{`Theographic Bible Metadata`}, []string{`""`, `3`, `[a]`}},
		{"strings", []string{`[region, city]`}, []string{`[]`, `[""]`, `region`}},
		{"item-id", []string{`Q9181`}, []string{`9181`, `P22`, `Q0123`, `""`}},
		{"theographic-id", []string{`recH5aFqTzpwfDSRi`}, []string{`H5aFqTzpwfDSRi`, `rec`, `[recH5aFqTzpwfDSRi]`}},
		{"tipnr-id", []string{`Abraham@Gen.11.26-1Pe`, `Haran@Gen.11.31-Act`, `Ur@Gen.11.28-Neh`, `Tribe of Levi`}, []string{`abraham`, `Abraham@`, `""`}},
		{"count", []string{`1`, `277`}, []string{`0`, `-3`, `many`, `1.5`}},
		{"confidence", []string{`0`, `1000`}, []string{`-1`, `1001`, `high`}},
		{"certainty", []string{`probable`, `possible`}, []string{`likely`, `""`}},
		{"chronology", []string{`traditional`}, []string{`modern`, `""`}},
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

// every note type's schema compiles, refuses unlisted properties and fixes
// instance_of.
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

// a property is alike in every schema but for its gaps and instance_of's const,
// its Wikidata ID is a property ID, and no derived name is a property.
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

			d = withoutKey(d, "x-gap")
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

// wikidataProperty is what Wikidata says of a property: its datatype, and whether
// an item's statement may use it, not only a qualifier or a reference.
type wikidataProperty struct {
	datatype  string
	statement bool
}

// wikidataProperties holds every x-wikidata ID, as Wikidata gave it on 2026-12-21.
var wikidataProperties = map[string]wikidataProperty{
	"P19":   {"wikibase-item", true},  // place of birth
	"P20":   {"wikibase-item", true},  // place of death
	"P22":   {"wikibase-item", true},  // father
	"P25":   {"wikibase-item", true},  // mother
	"P26":   {"wikibase-item", true},  // spouse
	"P31":   {"wikibase-item", true},  // instance of
	"P131":  {"wikibase-item", true},  // located in the administrative territorial entity
	"P155":  {"wikibase-item", true},  // follows
	"P248":  {"wikibase-item", false}, // stated in
	"P276":  {"wikibase-item", true},  // location
	"P361":  {"wikibase-item", true},  // part of
	"P459":  {"wikibase-item", false}, // determination method or standard
	"P460":  {"wikibase-item", true},  // said to be the same as
	"P463":  {"wikibase-item", true},  // member of
	"P569":  {"time", true},           // date of birth
	"P570":  {"time", true},           // date of death
	"P580":  {"time", true},           // start time
	"P582":  {"time", true},           // end time
	"P585":  {"time", true},           // point in time
	"P625":  {"globe-coordinate", true},
	"P710":  {"wikibase-item", true},  // participant
	"P958":  {"string", true},         // section, verse, paragraph, or clause
	"P1480": {"wikibase-item", false}, // sourcing circumstances
	"P2348": {"wikibase-item", true},  // time period
	"P3373": {"wikibase-item", true},  // sibling
}

// a property with a Wikidata ID holds its datatype, as a statement Wikidata
// allows, or records the gap with x-gap; only the listed properties are our own.
func TestTypeSchemas_AlignWithWikidata(t *testing.T) {
	docs := mustSchemaDocs(t)

	defs, ok := docs[commonSchema]["$defs"].(map[string]any)
	require.True(t, ok)

	gaps := map[string]bool{}
	recorded := map[string]bool{}
	ours := map[string]bool{}

	for _, file := range noteTypeSchemas() {
		properties, ok := docs[file]["properties"].(map[string]any)
		require.True(t, ok, file)

		for name, def := range properties {
			d, _ := def.(map[string]any)

			if _, ok := d["x-gap"]; ok {
				recorded[name] = true
			}

			id, ok := d["x-wikidata"].(string)
			if !ok {
				ours[name] = true

				continue
			}

			w, ok := wikidataProperties[id]
			require.True(t, ok, "%s: add %s to wikidataProperties", name, id)

			datatype := ""

			if ref, ok := d["$ref"].(string); ok {
				valueType, _ := defs[strings.TrimPrefix(ref, commonSchema+"#/$defs/")].(map[string]any)
				datatype, _ = valueType["x-datatype"].(string)
			}

			if datatype != w.datatype {
				gaps[fmt.Sprintf("%s holds %q, but %s is %s", name, datatype, id, w.datatype)] = true
			}

			if !w.statement {
				gaps[fmt.Sprintf("%s is a statement, but %s is only a qualifier or reference", name, id)] = true
			}
		}
	}

	for gap := range gaps {
		name, _, _ := strings.Cut(gap, " ")
		assert.True(t, recorded[name], "%s: record the gap with x-gap", gap)
	}

	assert.Equal(t, []string{
		"aliases", "border_of", "border_places", "coordinate_confidence", "place_type",
		"style", "theographic_id", "tipnr_id", "verse_count", "wikidata",
	}, slices.Sorted(maps.Keys(ours)), "a property of the project's own")
}
