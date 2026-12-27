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
	}}, model.Chapter{}, bible.Chapter{})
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
	}}, model.Chapter{}, bible.Chapter{})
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
		}}, model.Chapter{}, bible.Chapter{})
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
	}}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Lot: theographic_id is not in Theographic's people: "recApostles"`)
}
