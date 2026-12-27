package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapFields(t *testing.T) {
	document := []byte(`{"brief": {
		"theographic": {"people": {
			"rec1": {"fields": {"name": "Lot", "father": ["recAZ1svRqs8DDACR"]}},
			"rec2": {"fields": {"name": "Lot", "father": ["rec3", "recAZ1svRqs8DDACR"], "birth_year": -1950}},
			"rec3": {"fields": {"name": "Haran", "father": []}}
		}},
		"tipnr": {"Lot@Gen.11.27-2Pe": {"fathers": [{"id": "Haran@Gen.11.26-"}]}},
		"links": {"rec1": {"Lot@Gen.11.27-2Pe": "yes"}}
	}}`)

	const (
		theographicName   = "brief.theographic.people.{theographic_id}.fields.name"
		theographicFather = "brief.theographic.people.{theographic_id}.fields.father"
		tipnrFather       = "brief.tipnr.{tipnr_id}.fathers.#.id"
	)

	lot := map[string][]string{"theographic_id": {"rec1"}, "tipnr_id": {"Lot@Gen.11.27-2Pe"}}

	tests := map[string]struct {
		ids   map[string][]string
		paths []string
		want  string
	}{
		"one value":           {lot, []string{theographicName}, `{"field": "Lot"}`},
		"a list of one":       {lot, []string{theographicFather}, `{"field": ["recAZ1svRqs8DDACR"]}`},
		"a number":            {map[string][]string{"theographic_id": {"rec2"}}, []string{"brief.theographic.people.{theographic_id}.fields.birth_year"}, `{"field": -1950}`},
		"different values":    {map[string][]string{"theographic_id": {"rec1", "rec3"}}, []string{theographicName}, `{"field": ["Lot", "Haran"]}`},
		"the same value":      {map[string][]string{"theographic_id": {"rec1", "rec2"}}, []string{theographicName}, `{"field": "Lot"}`},
		"two lists":           {lot, []string{theographicFather, tipnrFather}, `{"field": ["recAZ1svRqs8DDACR", "Haran@Gen.11.26-"]}`},
		"in the paths' order": {lot, []string{tipnrFather, theographicFather}, `{"field": ["Haran@Gen.11.26-", "recAZ1svRqs8DDACR"]}`},
		"lists that overlap":  {map[string][]string{"theographic_id": {"rec1", "rec2"}}, []string{theographicFather}, `{"field": ["recAZ1svRqs8DDACR", "rec3"]}`},
		"a value and a list":  {lot, []string{theographicName, tipnrFather}, `{"field": ["Lot", "Haran@Gen.11.26-"]}`},
		"none of one ID":      {map[string][]string{"tipnr_id": lot["tipnr_id"]}, []string{theographicFather, tipnrFather}, `{"field": ["Haran@Gen.11.26-"]}`},
		"two IDs in a path":   {lot, []string{"brief.links.{theographic_id}.{tipnr_id}"}, `{"field": "yes"}`},
		"no ID in a path":     {nil, []string{"brief.theographic.people.rec1.fields.name"}, `{"field": "Lot"}`},
		"no value":            {lot, []string{"brief.theographic.people.{theographic_id}.fields.mother"}, `{}`},
		"an empty list":       {map[string][]string{"theographic_id": {"rec3"}}, []string{theographicFather}, `{}`},
	}

	for name, test := range tests {
		mapped, err := mapFields(document, test.ids, map[string][]string{"field": test.paths})
		require.NoError(t, err, name)
		assert.JSONEq(t, test.want, string(mapped), name)
	}
}

func TestMapFields_QuotedID(t *testing.T) {
	document := []byte(`{"groups": {"Sons of God (angels)": {"id": "Q1"}, "Zed": {"id": "Q2"}, "Zed's": {"id": "Q3"}}}`)
	fields := map[string][]string{
		"aliases":  {`groups.@keys.#(=="{name}")#`},
		"wikidata": {"groups.{name}.id"},
	}

	tests := map[string]string{
		"Sons of God (angels)": `{"aliases": ["Sons of God (angels)"], "wikidata": "Q1"}`,
		"Zed's":                `{"aliases": ["Zed's"], "wikidata": "Q3"}`,
	}

	for name, want := range tests {
		mapped, err := mapFields(document, map[string][]string{"name": {name}}, fields)
		require.NoError(t, err, name)
		assert.JSONEq(t, want, string(mapped), name)
	}
}
