package write

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/sources"
)

func TestGroupTIPNRIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{TIPNR: map[string]source.TIPNREntry{
		"Chaldea@Gen.11.28-Act": {},
		"Aaron@Exo.4.14-Heb":    {Tribe: "Tribe of Levi"},
	}}

	require.NoError(t, groupTIPNRIDsAreReal(allSources, &decisions.Decisions{Groups: map[string]decision.Group{
		"Chaldeans":     {TIPNRID: "Chaldea@Gen.11.28-Act"},
		"Tribe of Levi": {TIPNRID: "Tribe of Levi"},
		"Apostles":      {TheographicID: []string{"recApostles"}},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{Groups: map[string]decision.Group{
		"Chaldeans": {TIPNRID: "Chaldeans@Gen.11.28"},
	}}, Maps{}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Chaldeans: tipnr_id is not in TIPNR: "Chaldeans@Gen.11.28"`)
}

func TestGroupTheographicIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{
		TheographicGroups: map[string]source.TheographicGroup{"recApostles": {}, "recTwelve": {}},
		TheographicPeople: map[string]source.TheographicPerson{"recPeter": {}},
	}

	require.NoError(t, groupTheographicIDsAreReal(allSources, &decisions.Decisions{Groups: map[string]decision.Group{
		"Apostles":  {TheographicID: []string{"recApostles", "recTwelve"}},
		"Chaldeans": {TIPNRID: "Chaldea@Gen.11.28-Act"},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{Groups: map[string]decision.Group{
		"Apostles": {TheographicID: []string{"recApostles", "recPeter"}},
	}}, Maps{}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Apostles: theographic_id is not in Theographic's groups: "recPeter"`)
}

func TestPersonTIPNRIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{TIPNR: map[string]source.TIPNREntry{
		"Haran@Gen.11.26-":       {Kind: "PERSON(s)"},
		"Eshtemoa@Jos.15.50-1Ch": {Kind: "PLACE+PERSON"},
		"Haran@Gen.11.31-Act":    {Kind: "PLACE"},
		"Abib@Exo.13.4-Est":      {Kind: "OTHER"},
	}}

	require.NoError(t, personTIPNRIDsAreReal(allSources, &decisions.Decisions{People: map[string]decision.Person{
		"Haran (son of Terah)": {TIPNRID: "Haran@Gen.11.26-"},
		"Eshtemoa":             {TIPNRID: "Eshtemoa@Jos.15.50-1Ch"},
		"Lot":                  {TheographicID: []string{"recLot"}},
	}}))

	tests := map[string]string{
		"Haran@Gen.11.27":     `Haran: tipnr_id is not in TIPNR: "Haran@Gen.11.27"`,
		"Haran@Gen.11.31-Act": `Haran: tipnr_id is not a person in TIPNR: "Haran@Gen.11.31-Act"`,
		"Abib@Exo.13.4-Est":   `Haran: tipnr_id is not a person in TIPNR: "Abib@Exo.13.4-Est"`,
	}

	for id, want := range tests {
		_, err := NewNotes(allSources, &decisions.Decisions{People: map[string]decision.Person{
			"Haran": {TIPNRID: id},
		}}, Maps{}, model.Chapter{}, bible.Chapter{})
		require.EqualError(t, err, want)
	}
}

func TestPersonTheographicIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{
		TheographicPeople: map[string]source.TheographicPerson{"recLot": {}, "recLot2": {}},
		TheographicGroups: map[string]source.TheographicGroup{"recApostles": {}},
	}

	require.NoError(t, personTheographicIDsAreReal(allSources, &decisions.Decisions{People: map[string]decision.Person{
		"Lot":   {TheographicID: []string{"recLot", "recLot2"}},
		"Haran": {TIPNRID: "Haran@Gen.11.26-"},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{People: map[string]decision.Person{
		"Lot": {TheographicID: []string{"recLot", "recApostles"}},
	}}, Maps{}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Lot: theographic_id is not in Theographic's people: "recApostles"`)
}

func TestPlaceTIPNRIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{TIPNR: map[string]source.TIPNREntry{
		"Haran@Gen.11.31-Act":    {Kind: "PLACE"},
		"Eshtemoa@Jos.15.50-1Ch": {Kind: "PLACE+PERSON"},
		"Haran@Gen.11.26-":       {Kind: "PERSON(s)"},
		"Abib@Exo.13.4-Est":      {Kind: "OTHER"},
	}}

	require.NoError(t, placeTIPNRIDsAreReal(allSources, &decisions.Decisions{Places: map[string]decision.Place{
		"Haran (city)": {TIPNRID: "Haran@Gen.11.31-Act"},
		"Eshtemoa":     {TIPNRID: "Eshtemoa@Jos.15.50-1Ch"},
		"Shinar":       {TheographicID: []string{"recShinar"}},
	}}))

	tests := map[string]string{
		"Haran@Gen.11.32":   `Haran: tipnr_id is not in TIPNR: "Haran@Gen.11.32"`,
		"Haran@Gen.11.26-":  `Haran: tipnr_id is not a place in TIPNR: "Haran@Gen.11.26-"`,
		"Abib@Exo.13.4-Est": `Haran: tipnr_id is not a place in TIPNR: "Abib@Exo.13.4-Est"`,
	}

	for id, want := range tests {
		_, err := NewNotes(allSources, &decisions.Decisions{Places: map[string]decision.Place{
			"Haran": {TIPNRID: id},
		}}, Maps{}, model.Chapter{}, bible.Chapter{})
		require.EqualError(t, err, want)
	}
}

func TestPlaceTheographicIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{
		TheographicPlaces: map[string]source.TheographicPlace{"recBabylon": {}, "recBabel": {}},
		TheographicPeople: map[string]source.TheographicPerson{"recLot": {}},
	}

	require.NoError(t, placeTheographicIDsAreReal(allSources, &decisions.Decisions{Places: map[string]decision.Place{
		"Babylon": {TheographicID: []string{"recBabylon", "recBabel"}},
		"Haran":   {TIPNRID: "Haran@Gen.11.31-Act"},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{Places: map[string]decision.Place{
		"Babylon": {TheographicID: []string{"recBabylon", "recLot"}},
	}}, Maps{}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Babylon: theographic_id is not in Theographic's places: "recLot"`)
}

func TestPlaceOpenBibleIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{
		AncientPlaces: map[string]source.AncientPlace{"a217d18": {}},
		ModernPlaces:  map[string]source.ModernPlace{"m902bcf": {}},
	}

	require.NoError(t, placeOpenBibleIDsAreReal(allSources, &decisions.Decisions{Places: map[string]decision.Place{
		"Babylon": {OpenBible: "a217d18"},
		"Shinar":  {TheographicID: []string{"recShinar"}},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{Places: map[string]decision.Place{
		"Babylon": {OpenBible: "m902bcf"},
	}}, Maps{}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Babylon: openbible is not in OpenBible.info's ancient places: "m902bcf"`)
}

func TestEventTheographicIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{
		TheographicEvents: map[string]source.TheographicEvent{"recFlood": {}, "recFlood2": {}},
		TheographicPeople: map[string]source.TheographicPerson{"recLot": {}},
	}

	require.NoError(t, eventTheographicIDsAreReal(allSources, &decisions.Decisions{Events: map[string]decision.Event{
		"Flood": {TheographicID: []string{"recFlood", "recFlood2"}},
		"No ID": {Wikidata: "Q1"},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{Events: map[string]decision.Event{
		"Flood": {TheographicID: []string{"recFlood", "recLot"}},
	}}, Maps{}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Flood: theographic_id is not in Theographic's events: "recLot"`)
}

func TestPeriodTheographicIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{
		TheographicEvents: map[string]source.TheographicEvent{"recExile": {}, "recExile2": {}},
		TheographicPeople: map[string]source.TheographicPerson{"recLot": {}},
	}

	require.NoError(t, periodTheographicIDsAreReal(allSources, &decisions.Decisions{Periods: map[string]decision.Period{
		"Exile": {TheographicID: []string{"recExile", "recExile2"}},
		"No ID": {Wikidata: "Q1"},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{Periods: map[string]decision.Period{
		"Exile": {TheographicID: []string{"recExile", "recLot"}},
	}}, Maps{}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Exile: theographic_id is not in Theographic's events: "recLot"`)
}

func TestEventVersesAreReal(t *testing.T) {
	genesis15, err := bible.ParseChapter("genesis-15")
	require.NoError(t, err)

	allSources := &sources.Sources{BibleText: []source.Verse{
		{Chapter: genesis15, Number: "7"},
		{Chapter: genesis15, Number: "21"},
	}}

	require.NoError(t, eventVersesAreReal(allSources, &decisions.Decisions{Events: map[string]decision.Event{
		"Covenant of the pieces": {Verses: []string{"Gen.15.7-21"}},
		"Tower of Babel":         {TheographicID: []string{"recBabel"}},
	}}))

	tests := map[string]string{
		"Gen.15.6-21": `Covenant: verse is not in the Bible text: "Gen.15.6"`,
		"Gen.15.7-22": `Covenant: verse is not in the Bible text: "Gen.15.22"`,
	}

	for verses, want := range tests {
		_, err := NewNotes(allSources, &decisions.Decisions{Events: map[string]decision.Event{
			"Covenant": {Verses: []string{verses}},
		}}, Maps{}, model.Chapter{}, genesis15)
		require.EqualError(t, err, want)
	}
}
