package write

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/source"
)

func TestNewDocument(t *testing.T) {
	allDecisions, err := decisions.Load(fstest.MapFS{
		"genesis-11.yaml": {Data: []byte(`
people:
  Lot:
    theographic_id: rec1
    choose:
      spouse: []
  Peleg:
    theographic_id: rec2
links:
  27:
    - Haran: Haran (son of Terah)
    - Lot: ~
skip:
  rec3: everywhere
  rec4: [27]
`)},
		"genesis-12.yaml": {Data: []byte("places: {Shechem: {theographic_id: [rec5, rec6], certainty: probable}}")},
	})
	require.NoError(t, err)

	document, err := newDocument(brief.Brief{
		Chapter: "Genesis 11",
		Theographic: brief.Theographic{People: map[string]source.TheographicPerson{
			"rec1": {ID: "rec1", Fields: source.TheographicPersonFields{Name: "Lot", BirthYear: "-1950"}},
		}},
	}, allDecisions)
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"brief": {
			"chapter": "Genesis 11",
			"verses": [],
			"theographic": {
				"people": {"rec1": {"id": "rec1", "fields": {"name": "Lot", "birth_year": "-1950"}}},
				"places": {}, "groups": {}, "events": {}
			},
			"tipnr": {},
			"openbible": {"ancient_places": {}, "modern_places": {}},
			"names": {}
		},
		"decisions": {
			"people": {
				"Lot": {"theographic_id": ["rec1"], "choose": {"spouse": []}},
				"Peleg": {"theographic_id": ["rec2"]}
			},
			"places": {"Shechem": {"theographic_id": ["rec5", "rec6"], "certainty": "probable"}},
			"groups": {}, "events": {}, "periods": {},
			"links": {"genesis-11": {"27": [{"Haran": "Haran (son of Terah)"}, {"Lot": null}]}, "genesis-12": null},
			"skip": {"genesis-11": {"rec3": "everywhere", "rec4": [27]}, "genesis-12": null}
		}
	}`, string(document))
}
