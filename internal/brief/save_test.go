package brief

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/source"
)

func TestSave(t *testing.T) {
	verses := []string{"left out"}

	saved, err := Save(Brief{
		Chapter: "Genesis 11",
		Verses: []Verse{
			{
				Number: "28",
				Text:   "Haran died in his native land, in Ur of the Chaldeans.",
				Names: Names{
					TIPNR:       []TIPNRName{{ID: "Haran@Gen.11.26-", Names: []source.TIPNRName{{Name: "Haran"}}, Occurrence: "a"}},
					Theographic: []string{"recHaran"},
				},
				Places:        Places{Theographic: []string{"recUr"}, OpenBible: []string{"a6cf75c"}},
				Events:        []string{"recLifetime"},
				RelatedVerses: []source.CrossReference{{From: "Gen.11.28", ToFirst: "Acts.7.2", ToLast: "Acts.7.4", Votes: 0}},
			},
			{Number: "29"},
		},
		Theographic: Theographic{
			People: map[string]source.TheographicPerson{"recHaran": {ID: "recHaran", Fields: source.TheographicPersonFields{Name: "Haran", BirthYear: "-2055", Verses: verses, VerseCount: 1}}},
			Places: map[string]source.TheographicPlace{"recUr": {ID: "recUr", Fields: source.TheographicPlaceFields{ESVName: "Ur", Verses: verses, VerseCount: 1}}},
			Events: map[string]source.TheographicEvent{"recLifetime": {ID: "recLifetime", Fields: source.TheographicEventFields{Title: "Lifetime of Terah", Dates: source.TheographicEventDates{StartTime: -2126, EndTime: -1921}, Verses: []string{"[[genesis-11#^v26|Genesis 11:26]]"}}}},
		},
		TIPNR: map[string]TIPNREntry{"Haran@Gen.11.26-": {
			TIPNREntry: source.TIPNREntry{
				ID: "Haran@Gen.11.26-", Kind: "PERSON(s)",
				Fathers: []source.TIPNRLink{{ID: "Terah@Gen.11.24-Luk"}},
				Forms:   []source.TIPNRForm{{Significance: "Named", Names: []source.TIPNRName{{Name: "Haran"}}, Verses: verses}},
			},
			SharesNameWith: []Namesake{{ID: "Haran@1Ch.23.9", Description: "Levite living at the time of Divided Monarchy"}},
		}},
		OpenBible: OpenBible{
			AncientPlaces: map[string]source.AncientPlace{"a6cf75c": {
				ID: "a6cf75c", Name: "Ur 1", Verses: []source.PlaceVerse{{OSIS: "left out"}},
				Sites: []source.Site{{ID: "m240af5", Locations: []source.Location{{LatLon: source.LatLon{37.147778, 38.784444}}}}},
			}},
			ModernPlaces: map[string]source.ModernPlace{"m240af5": {ID: "m240af5", Name: "Urfa", LonLat: "38.784444,37.147778"}},
		},
		Names: map[string]string{"recHaran": "Haran", "recUr": "Ur", "recLifetime": "Lifetime of Terah"},
	})
	require.NoError(t, err)
	assert.Equal(t, `brief:
  chapter: Genesis 11
  verses:
    - number: "28"
      text: Haran died in his native land, in Ur of the Chaldeans.
      names:
        tipnr:
          - id: Haran@Gen.11.26-
            names:
              - name: Haran
            occurrence: a
        theographic:
          - recHaran
      places:
        theographic:
          - recUr
        openbible:
          - a6cf75c
      events:
        - recLifetime
      related_verses:
        - from: Gen.11.28
          to_first: Acts.7.2
          to_last: Acts.7.4
          votes: 0
    - number: "29"
      text: ""
  theographic:
    people:
      recHaran:
        id: recHaran
        fields:
          name: Haran
          birth_year: "-2055"
          verse_count: 1
    places:
      recUr:
        id: recUr
        fields:
          esv_name: Ur
          verse_count: 1
    groups: {}
    events:
      recLifetime:
        id: recLifetime
        fields:
          title: Lifetime of Terah
          start_time: -2126
          end_time: -1921
          verses:
            - '[[genesis-11#^v26|Genesis 11:26]]'
  tipnr:
    Haran@Gen.11.26-:
      id: Haran@Gen.11.26-
      kind: PERSON(s)
      fathers:
        - id: Terah@Gen.11.24-Luk
      forms:
        - significance: Named
          names:
            - name: Haran
      shares_name_with:
        - id: Haran@1Ch.23.9
          description: Levite living at the time of Divided Monarchy
  openbible:
    ancient_places:
      a6cf75c:
        id: a6cf75c
        name: Ur 1
        sites:
          - id: m240af5
            score:
              total: 0
            locations:
              - lat_lon: [37.147778, 38.784444]
    modern_places:
      m240af5:
        id: m240af5
        name: Urfa
        lonlat: 38.784444,37.147778
  names:
    recHaran: Haran
    recLifetime: Lifetime of Terah
    recUr: Ur
`, string(saved))
}
