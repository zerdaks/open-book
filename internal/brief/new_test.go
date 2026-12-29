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
	recExodus := source.TheographicEvent{ID: "recExodus", Fields: source.TheographicEventFields{Title: "Exodus", PartOf: []string{"recMosesLife"}, Verses: []string{}}}
	recMosesLife := source.TheographicEvent{ID: "recMosesLife", Fields: source.TheographicEventFields{Title: "Lifetime of Moses", Verses: []string{}}}

	egypt := source.AncientPlace{
		ID: "a1", Verses: []source.PlaceVerse{{OSIS: "Exod.7.11"}},
		Sites: []source.Site{{ID: "m1"}, {ID: "a2"}, {Special: "not_a_place"}},
	}
	goshen := source.AncientPlace{ID: "a2", Sites: []source.Site{{ID: "m2"}, {ID: "a3"}}}

	linkedPlagues := recPlagues
	linkedPlagues.Fields.Verses = []string{"[[exodus-7#^v10|Exodus 7:10]]"}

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
			"Exod.7.10": {
				{From: "Exod.7.10", ToFirst: "Exod.7.11", ToLast: "Exod.7.11", Votes: 5},
				{From: "Exod.7.10", ToFirst: "Exod.8.5", ToLast: "Exod.8.5", Votes: 8},
			},
			"Exod.8.5": {{From: "Exod.8.5", ToFirst: "Exod.7.19", ToLast: "Exod.7.19"}},
		},
	}

	made, err := New(all, exodus7)
	require.NoError(t, err)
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
				Places: Places{Theographic: []string{"recEgypt"}},
				Events: []string{"recPlagues"},
				RelatedVerses: []RelatedVerse{
					{Link: "[[exodus-8#^v5|Exodus 8:5]]", Score: 8},
					{Link: "[[exodus-7#^v11|Exodus 7:11]]", Score: 5},
				},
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
			Events: map[string]source.TheographicEvent{"recPlagues": linkedPlagues, "recExodus": recExodus, "recMosesLife": recMosesLife},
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
		},
	}, made)
}

func TestNewTheographic_OtherNames(t *testing.T) {
	babel := source.TheographicPlace{ID: "recBabel"}
	babylon := source.TheographicPlace{ID: "recBabylon", Fields: source.TheographicPlaceFields{OtherNames: []string{"recPekod", "recBabel"}}}

	all := &sources.Sources{TheographicPlaces: map[string]source.TheographicPlace{
		"recBabel":   babel,
		"recBabylon": babylon,
		"recPekod":   {ID: "recPekod"},
		"recChaldea": {ID: "recChaldea", Fields: source.TheographicPlaceFields{OtherNames: []string{"recBabylon"}}}, // the chapter doesn't name Babylon
		"recEgypt":   {ID: "recEgypt", Fields: source.TheographicPlaceFields{OtherNames: []string{"recMizraim"}}},
	}}

	theographic := newTheographic(all, []Verse{{Places: Places{Theographic: []string{"recBabel"}}}})

	assert.Equal(t, map[string]source.TheographicPlace{"recBabel": babel, "recBabylon": babylon}, theographic.Places)
}

func TestVerseLinks(t *testing.T) {
	genesis11, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	genesis12, err := bible.ParseChapter("genesis-12")
	require.NoError(t, err)

	all := &sources.Sources{
		BibleText: []source.Verse{
			{Chapter: genesis11, Number: "26"},
			{Chapter: genesis11, Number: "27"},
			{Chapter: genesis11, Number: "28"},
			{Chapter: genesis11, Number: "32"},
			{Chapter: genesis12, Number: "1"},
			{Chapter: genesis12, Number: "2"},
		},
		TheographicVerses: map[string]source.TheographicVerse{
			"rec26": {Fields: source.TheographicVerseFields{OSISRef: "Gen.11.26"}},
			"rec27": {Fields: source.TheographicVerseFields{OSISRef: "Gen.11.27"}},
			"rec32": {Fields: source.TheographicVerseFields{OSISRef: "Gen.11.32"}},
			"rec1":  {Fields: source.TheographicVerseFields{OSISRef: "Gen.12.1"}},
			"rec2":  {Fields: source.TheographicVerseFields{OSISRef: "Gen.12.2"}},
		},
	}

	assert.Equal(t, []string{
		"[[genesis-11#^v26|Genesis 11:26–27]]",
		"[[genesis-11#^v32|Genesis 11:32]]",
		"[[genesis-12#^v1|Genesis 12:1–2]]",
	}, verseLinks(all, []string{"rec2", "rec32", "rec27", "rec1", "rec26"}))
	assert.Empty(t, verseLinks(all, nil))
}

func TestNewRelatedVerses(t *testing.T) {
	var all sources.Sources

	for _, chapter := range []struct {
		name    string
		numbers []string
	}{
		{"genesis-11", []string{"31", "32"}},
		{"genesis-12", []string{"1"}},
		{"isaiah-41", []string{"6", "7"}},
		{"ephesians-6", []string{"23"}},
		{"philippians-1", []string{"2"}},
	} {
		parsed, err := bible.ParseChapter(chapter.name)
		require.NoError(t, err)

		for _, number := range chapter.numbers {
			all.BibleText = append(all.BibleText, source.Verse{Chapter: parsed, Number: number})
		}
	}

	related, err := newRelatedVerses(&all, versePositions(&all), []source.CrossReference{
		{ToFirst: "Gen.12.1", ToLast: "Gen.12.1", Votes: -2},
		{ToFirst: "Isa.41.7", ToLast: "Isa.41.7", Votes: 3},
		{ToFirst: "Eph.6.23", ToLast: "Phil.1.2", Votes: 0},
		{ToFirst: "Gen.11.32", ToLast: "Gen.12.1", Votes: 3},
		{ToFirst: "Isa.41.6", ToLast: "Isa.41.7", Votes: 9},
		{ToFirst: "Gen.11.32", ToLast: "Gen.11.32", Votes: 3},
	})
	require.NoError(t, err)
	assert.Equal(t, []RelatedVerse{
		{Link: "[[isaiah-41#^v6|Isaiah 41:6–7]]", Score: 9},
		{Link: "[[genesis-11#^v32|Genesis 11:32]]", Score: 3}, // the same score, so in the Bible's order
		{Link: "[[genesis-11#^v32|Genesis 11:32–12:1]]", Score: 3},
		{Link: "[[isaiah-41#^v7|Isaiah 41:7]]", Score: 3},
		{Link: "[[ephesians-6#^v23|Ephesians 6:23–Philippians 1:2]]", Score: 0},
		{Link: "[[genesis-12#^v1|Genesis 12:1]]", Score: -2},
	}, related)
}

func TestNewRelatedVerses_NotInTheBibleText(t *testing.T) {
	positions := map[string]int{"Gen.11.32": 0}

	for name, reference := range map[string]source.CrossReference{
		"the first verse": {ToFirst: "Gen.11.33", ToLast: "Gen.11.32"},
		"the last verse":  {ToFirst: "Gen.11.32", ToLast: "Gen.11.33"},
	} {
		_, err := newRelatedVerses(nil, positions, []source.CrossReference{reference})
		require.EqualError(t, err, "related verse not in the Bible text: Gen.11.33", name)
	}
}
