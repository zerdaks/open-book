package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMapFields(t *testing.T) {
	document := []byte(`{"brief": {
		"theographic": {"people": {
			"rec1": {"fields": {"name": "Lot", "father": ["recAZ1svRqs8DDACR"]}},
			"rec2": {"fields": {"name": "Lot", "father": ["rec3", "recAZ1svRqs8DDACR"], "birth_year": -1950}}
		}},
		"tipnr": {"Lot@Gen.11.27-2Pe": {"fathers": [{"id": "Haran@Gen.11.26-"}]}},
		"links": {"rec1": {"Lot@Gen.11.27-2Pe": "yes"}}
	}}`)

	const (
		theographicFather = "brief.theographic.people.{theographic_id}.fields.father"
		tipnrFather       = "brief.tipnr.{tipnr_id}.fathers.#.id"
	)

	lot := map[string][]string{"theographic_id": {"rec1"}, "tipnr_id": {"Lot@Gen.11.27-2Pe"}}

	tests := map[string]struct {
		ids   map[string][]string
		paths []string
		want  []string
	}{
		"both sources":        {lot, []string{theographicFather, tipnrFather}, []string{"recAZ1svRqs8DDACR", "Haran@Gen.11.26-"}},
		"in the paths' order": {lot, []string{tipnrFather, theographicFather}, []string{"Haran@Gen.11.26-", "recAZ1svRqs8DDACR"}},
		"several of one ID":   {map[string][]string{"theographic_id": {"rec1", "rec2"}}, []string{theographicFather}, []string{"recAZ1svRqs8DDACR", "rec3"}},
		"none of one ID":      {map[string][]string{"tipnr_id": lot["tipnr_id"]}, []string{theographicFather, tipnrFather}, []string{"Haran@Gen.11.26-"}},
		"two IDs in a path":   {lot, []string{"brief.links.{theographic_id}.{tipnr_id}"}, []string{"yes"}},
		"no ID in a path":     {nil, []string{"brief.theographic.people.rec1.fields.name"}, []string{"Lot"}},
		"a number":            {map[string][]string{"theographic_id": {"rec2"}}, []string{"brief.theographic.people.{theographic_id}.fields.birth_year"}, []string{"-1950"}},
	}

	for name, test := range tests {
		mapped := mapFields(document, test.ids, map[string][]string{"field": test.paths})
		assert.Equal(t, map[string][]string{"field": test.want}, mapped, name)
	}

	noValue := map[string][]string{"mother": {"brief.theographic.people.{theographic_id}.fields.mother"}}
	assert.Empty(t, mapFields(document, lot, noValue), "a field with no values")
}
