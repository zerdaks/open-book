package brief

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/sources"
)

func TestNew(t *testing.T) {
	exodus7, err := bible.ParseChapter("exodus-7")
	require.NoError(t, err)

	exodus8, err := bible.ParseChapter("exodus-8")
	require.NoError(t, err)

	aaronNames := []source.TIPNRName{{Name: "Aaron"}}
	aaron := source.TIPNREntry{
		ID: "Aaron@Exo.4.14-Heb", Description: "High Priest",
		Forms: []source.TIPNRForm{{Names: aaronNames, Verses: []string{"Exo.7.10a", "Exo.7.10b", "Exo.8.5", "LXX.Exo.7.10"}}},
	}
	nile := source.TIPNREntry{ID: "Nile@Gen.41.1-Zec", Forms: []source.TIPNRForm{{Verses: []string{"Exo.7.11"}}}}

	recAaron := source.TheographicPerson{ID: "recAaron", Fields: source.TheographicPersonFields{
		Name: "Aaron", DisplayTitle: "Aaron (brother of Moses)", Father: []string{"recAmram"}, MemberOf: []string{"recLevi"},
		Verses: []string{"recExodus8"},
	}}
	recEgypt := source.TheographicPlace{ID: "recEgypt", Fields: source.TheographicPlaceFields{DisplayTitle: "Egypt", PartOf: []string{"recAfrica"}}}
	recNation := source.TheographicGroup{ID: "recNation", Fields: source.TheographicGroupFields{Name: "Nation of Israel"}}
	recLevi := source.TheographicGroup{ID: "recLevi", Fields: source.TheographicGroupFields{Name: "Tribe of Levi", Members: []string{"recMiriam"}}}
	recPlagues := source.TheographicEvent{ID: "recPlagues", Fields: source.TheographicEventFields{Title: "Plagues", PartOf: []string{"recExodus"}, Verses: []string{"recExodus7"}}}
	recExodus := source.TheographicEvent{ID: "recExodus", Fields: source.TheographicEventFields{Title: "Exodus", PartOf: []string{"recMosesLife"}}}
	recMosesLife := source.TheographicEvent{ID: "recMosesLife", Fields: source.TheographicEventFields{Title: "Lifetime of Moses"}}

	egypt := source.AncientPlace{
		ID: "a1", Verses: []source.PlaceVerse{{OSIS: "Exod.7.11"}},
		Sites: []source.Site{{ID: "m1"}, {ID: "a2"}, {Special: "not_a_place"}},
	}
	goshen := source.AncientPlace{ID: "a2", Sites: []source.Site{{ID: "m2"}, {ID: "a3"}}}

	related := []source.CrossReference{
		{From: "Exod.7.10", ToFirst: "Exod.4.3", ToLast: "Exod.4.3", Votes: 5},
		{From: "Exod.7.10", ToFirst: "Exod.7.9", ToLast: "Exod.7.9", Votes: 8},
	}

	all := &sources.Sources{
		BibleText: []source.Verse{
			{Chapter: exodus7, Number: "10", Text: "Aaron threw his staff down"},
			{Chapter: exodus7, Number: "11"},
			{Chapter: exodus8, Number: "5", Text: "Tell Aaron"},
		},
		TheographicPeople: map[string]source.TheographicPerson{
			"recAaron":  recAaron,
			"recAmram":  {ID: "recAmram", Fields: source.TheographicPersonFields{DisplayTitle: "Amram"}},
			"recMiriam": {ID: "recMiriam", Fields: source.TheographicPersonFields{DisplayTitle: "Miriam"}},
			"recMoses":  {ID: "recMoses", Fields: source.TheographicPersonFields{DisplayTitle: "Moses"}},
		},
		TheographicPlaces: map[string]source.TheographicPlace{
			"recEgypt":  recEgypt,
			"recAfrica": {ID: "recAfrica", Fields: source.TheographicPlaceFields{DisplayTitle: "Africa"}},
		},
		TheographicGroups: map[string]source.TheographicGroup{"recNation": recNation, "recLevi": recLevi},
		TheographicEvents: map[string]source.TheographicEvent{
			"recPlagues": recPlagues, "recExodus": recExodus, "recMosesLife": recMosesLife,
			"recBirth": {ID: "recBirth", Fields: source.TheographicEventFields{Title: "Birth of Moses", PartOf: []string{"recMosesLife"}}},
		},
		TheographicVerses: map[string]source.TheographicVerse{
			"recExodus7": {ID: "recExodus7", Fields: source.TheographicVerseFields{
				OSISRef: "Exod.7.10", People: []string{"recAaron"}, Groups: []string{"recNation"},
				Places: []string{"recEgypt"}, Events: []string{"recPlagues"},
			}},
			"recExodus8": {ID: "recExodus8", Fields: source.TheographicVerseFields{OSISRef: "Exod.8.5", People: []string{"recMoses"}}},
		},
		TIPNR: map[string]source.TIPNREntry{
			"Aaron@Exo.4.14-Heb": aaron,
			"Nile@Gen.41.1-Zec":  nile,
			"Aaron@1Ch.12.27":    {ID: "Aaron@1Ch.12.27", Description: "Levite"},
			"Aaron@Num.33.38":    {ID: "Aaron@Num.33.38", OpenBibleName: "Mount Aaron"},
		},
		AncientPlaces: map[string]source.AncientPlace{"a1": egypt, "a2": goshen, "a3": {ID: "a3"}},
		ModernPlaces:  map[string]source.ModernPlace{"m1": {ID: "m1"}, "m2": {ID: "m2"}},
		CrossReferences: map[string][]source.CrossReference{
			"Exod.7.10": related,
			"Exod.8.5":  {{From: "Exod.8.5", ToFirst: "Exod.7.19", ToLast: "Exod.7.19"}},
		},
	}

	assert.Equal(t, Brief{
		Chapter: "Exodus 7",
		Verses: []Verse{
			{
				Number: "10",
				Text:   "Aaron threw his staff down",
				Names: Names{
					TIPNR: []TIPNRName{
						{ID: "Aaron@Exo.4.14-Heb", Names: aaronNames, Occurrence: "a"},
						{ID: "Aaron@Exo.4.14-Heb", Names: aaronNames, Occurrence: "b"},
					},
					Theographic: []string{"recAaron", "recNation"},
				},
				Places:        Places{Theographic: []string{"recEgypt"}},
				Events:        []string{"recPlagues"},
				RelatedVerses: related, // in the source's order, not by votes
			},
			{
				Number: "11",
				Names:  Names{TIPNR: []TIPNRName{{ID: "Nile@Gen.41.1-Zec"}}},
				Places: Places{OpenBible: []string{"a1"}},
			},
		},
		Theographic: Theographic{
			People: map[string]source.TheographicPerson{"recAaron": recAaron},
			Places: map[string]source.TheographicPlace{"recEgypt": recEgypt},
			Groups: map[string]source.TheographicGroup{"recNation": recNation, "recLevi": recLevi}, // the verse's, and Aaron's
			Events: map[string]source.TheographicEvent{"recPlagues": recPlagues, "recExodus": recExodus, "recMosesLife": recMosesLife},
		},
		TIPNR: map[string]TIPNREntry{
			"Aaron@Exo.4.14-Heb": {TIPNREntry: aaron, SharesNameWith: []Namesake{
				{ID: "Aaron@1Ch.12.27", Description: "Levite"},
				{ID: "Aaron@Num.33.38", Description: "Mount Aaron"},
			}},
			"Nile@Gen.41.1-Zec": {TIPNREntry: nile},
		},
		OpenBible: OpenBible{
			AncientPlaces: map[string]source.AncientPlace{"a1": egypt, "a2": goshen}, // goshen is a site, and its own sites are left out
			ModernPlaces:  map[string]source.ModernPlace{"m1": {ID: "m1"}},
		},
		Names: map[string]string{
			"recAaron":     "Aaron (brother of Moses)",
			"recAmram":     "Amram",
			"recMiriam":    "Miriam",
			"recEgypt":     "Egypt",
			"recAfrica":    "Africa",
			"recNation":    "Nation of Israel",
			"recLevi":      "Tribe of Levi",
			"recPlagues":   "Plagues",
			"recExodus":    "Exodus",
			"recMosesLife": "Lifetime of Moses",
			"recExodus7":   "Exod.7.10",
		},
	}, New(all, exodus7))
}
