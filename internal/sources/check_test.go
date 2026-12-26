package sources

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/source"
)

func TestCheck_CrossReferenceVersesAreReal(t *testing.T) {
	matthew17, err := bible.ParseChapter("matthew-17")
	require.NoError(t, err)

	check := func(from, first, last string) error {
		return (&Sources{
			BibleText: []source.Verse{
				{Chapter: matthew17, Number: "20", Text: "Because you have so little faith"},
				{Chapter: matthew17, Number: "21"},
			},
			CrossReferences: map[string][]source.CrossReference{from: {{From: from, ToFirst: first, ToLast: last}}},
		}).Check()
	}

	require.NoError(t, check("Matt.17.20", "Matt.17.20", "Matt.17.20"))
	require.NoError(t, check("Matt.17.20", "Matt.17.20", "Matt.17.21"), "empty in the BSB")

	require.ErrorIs(t, check("Matt.17.28", "Matt.17.20", "Matt.17.20"), errNoVerse, "from")
	require.ErrorIs(t, check("Matt.17.20", "Matt.17.28", "Matt.17.20"), errNoVerse, "first")
	require.ErrorIs(t, check("Matt.17.20", "Matt.17.20", "Matt.17.28"), errNoVerse, "last")
}

func TestCheck_TheographicVersesAreReal(t *testing.T) {
	matthew17, err := bible.ParseChapter("matthew-17")
	require.NoError(t, err)

	check := func(verse string) error {
		return (&Sources{
			BibleText: []source.Verse{{Chapter: matthew17, Number: "20"}},
			TheographicVerses: map[string]source.TheographicVerse{
				"rec1": {ID: "rec1", Fields: source.TheographicVerseFields{OSISRef: verse}},
			},
		}).Check()
	}

	require.NoError(t, check("Matt.17.20"))
	require.ErrorIs(t, check("Matt.17.28"), errNoVerse)
}

func TestCheck_AncientPlaceVersesAreReal(t *testing.T) {
	matthew17, err := bible.ParseChapter("matthew-17")
	require.NoError(t, err)

	check := func(verses ...source.PlaceVerse) error {
		return (&Sources{
			BibleText:     []source.Verse{{Chapter: matthew17, Number: "20"}},
			AncientPlaces: map[string]source.AncientPlace{"a1": {ID: "a1", Verses: verses}},
		}).Check()
	}

	require.NoError(t, check(source.PlaceVerse{OSIS: "Matt.17.20"}))
	require.ErrorIs(t, check(source.PlaceVerse{OSIS: "Matt.17.20"}, source.PlaceVerse{OSIS: "Matt.17.28"}), errNoVerse)
}

func TestCheck_TIPNRVersesAreReal(t *testing.T) {
	exodus7, err := bible.ParseChapter("exodus-7")
	require.NoError(t, err)

	check := func(verses ...string) error {
		return (&Sources{
			BibleText: []source.Verse{{Chapter: exodus7, Number: "10"}},
			TIPNR: map[string]source.TIPNREntry{
				"Aaron@Exo.4.14-Heb": {Forms: []source.TIPNRForm{{Verses: verses}}},
			},
		}).Check()
	}

	require.NoError(t, check("Exo.7.10", "Exo.7.10b"))
	require.NoError(t, check("LXX.Est.3.1"), "the Septuagint's")

	require.ErrorIs(t, check("Exo.7.10", "Exo.7.28"), errNoVerse)
	require.ErrorIs(t, check("Exo.7.28b"), errNoVerse, "with a letter")
	require.ErrorIs(t, check("Exod.7.10"), errNoVerse, "not TIPNR's code")
	require.ErrorContains(t, check("Exo.7.28b"), `Aaron@Exo.4.14-Heb: `+errNoVerse.Error()+`: "Exo.7.28b"`)
}

func TestTIPNRVerse(t *testing.T) {
	tests := map[string][2]string{
		"Exo.7.10":    {"Exod.7.10", ""},
		"Exo.7.10b":   {"Exod.7.10", "b"},
		"LXX.Est.3.1": {".Est.3.1", ""}, // no verse of the Bible text
	}

	for verse, want := range tests {
		id, occurrence := TIPNRVerse(verse)
		assert.Equal(t, want, [2]string{id, occurrence}, verse)
	}
}

func TestCheck_BirthAndDeathPlacesAreReal(t *testing.T) {
	check := func(birth, death []string) error {
		return (&Sources{
			TheographicPeople: map[string]source.TheographicPerson{
				"rec1": {ID: "rec1", Fields: source.TheographicPersonFields{BirthPlace: birth, DeathPlace: death}},
			},
			TheographicPlaces: map[string]source.TheographicPlace{"recUr": {ID: "recUr"}, "recHebron": {ID: "recHebron"}},
		}).Check()
	}

	require.NoError(t, check([]string{"recUr"}, []string{"recHebron"}))
	require.NoError(t, check(nil, nil), "neither is known")

	require.ErrorIs(t, check([]string{"recHaran"}, []string{"recHebron"}), errNoPlace, "birth place")
	require.ErrorIs(t, check([]string{"recUr"}, []string{"recHaran"}), errNoPlace, "death place")
}

func TestCheck_LinksAreReal(t *testing.T) {
	genesis12, err := bible.ParseChapter("genesis-12")
	require.NoError(t, err)

	bibleText := []source.Verse{{Chapter: genesis12, Number: "1"}}
	person, place, group, event, verse := []string{"recPerson"}, []string{"recPlace"}, []string{"recGroup"}, []string{"recEvent"}, []string{"recVerse"}

	good := &Sources{
		BibleText: bibleText,
		TheographicPeople: map[string]source.TheographicPerson{
			"recPerson": {Fields: source.TheographicPersonFields{BirthPlace: place, DeathPlace: place, MemberOf: group, Verses: verse}},
			"no links":  {},
		},
		TheographicPlaces: map[string]source.TheographicPlace{"recPlace": {Fields: source.TheographicPlaceFields{Verses: verse}}},
		TheographicGroups: map[string]source.TheographicGroup{"recGroup": {Fields: source.TheographicGroupFields{Members: person}}},
		TheographicEvents: map[string]source.TheographicEvent{
			"recEvent": {Fields: source.TheographicEventFields{Participants: person, Groups: group, Locations: place, Verses: verse}},
		},
		TheographicVerses: map[string]source.TheographicVerse{
			"recVerse": {Fields: source.TheographicVerseFields{OSISRef: "Gen.12.1", People: person, Groups: group, Places: place, Events: event}},
		},
	}
	require.NoError(t, good.Check())

	missing := []string{"missing"}

	bad := map[error]map[string]*Sources{
		errNoPerson: {
			"group, Members":      {TheographicGroups: map[string]source.TheographicGroup{"rec1": {Fields: source.TheographicGroupFields{Members: missing}}}},
			"event, Participants": {TheographicEvents: map[string]source.TheographicEvent{"rec1": {Fields: source.TheographicEventFields{Participants: missing}}}},
			"verse, People":       {TheographicVerses: map[string]source.TheographicVerse{"rec1": {Fields: source.TheographicVerseFields{OSISRef: "Gen.12.1", People: missing}}}},
		},
		errNoPlace: {
			"event, Locations": {TheographicEvents: map[string]source.TheographicEvent{"rec1": {Fields: source.TheographicEventFields{Locations: missing}}}},
			"verse, Places":    {TheographicVerses: map[string]source.TheographicVerse{"rec1": {Fields: source.TheographicVerseFields{OSISRef: "Gen.12.1", Places: missing}}}},
		},
		errNoGroup: {
			"person, MemberOf": {TheographicPeople: map[string]source.TheographicPerson{"rec1": {Fields: source.TheographicPersonFields{MemberOf: missing}}}},
			"event, Groups":    {TheographicEvents: map[string]source.TheographicEvent{"rec1": {Fields: source.TheographicEventFields{Groups: missing}}}},
			"verse, Groups":    {TheographicVerses: map[string]source.TheographicVerse{"rec1": {Fields: source.TheographicVerseFields{OSISRef: "Gen.12.1", Groups: missing}}}},
		},
		errNoEvent: {
			"verse, Events": {TheographicVerses: map[string]source.TheographicVerse{"rec1": {Fields: source.TheographicVerseFields{OSISRef: "Gen.12.1", Events: missing}}}},
		},
		errNoVerseEntry: {
			"person, Verses": {TheographicPeople: map[string]source.TheographicPerson{"rec1": {Fields: source.TheographicPersonFields{Verses: missing}}}},
			"place, Verses":  {TheographicPlaces: map[string]source.TheographicPlace{"rec1": {Fields: source.TheographicPlaceFields{Verses: missing}}}},
			"event, Verses":  {TheographicEvents: map[string]source.TheographicEvent{"rec1": {Fields: source.TheographicEventFields{Verses: missing}}}},
		},
	}
	for want, tests := range bad {
		for name, sources := range tests {
			sources.BibleText = bibleText
			require.ErrorIs(t, sources.Check(), want, name)
		}
	}
}

func TestCheck_OpenBibleLinksAreReal(t *testing.T) {
	check := func(link string) error {
		return (&Sources{
			TheographicPlaces: map[string]source.TheographicPlace{
				"rec1": {ID: "rec1", Fields: source.TheographicPlaceFields{OpenBibleURI: link}},
			},
			AncientPlaces: map[string]source.AncientPlace{"aea17b7": {ID: "aea17b7"}},
		}).Check()
	}

	require.NoError(t, check("https://www.openbible.info/geo/ancient/aea17b7"))
	require.NoError(t, check(""), "no link")
	require.ErrorIs(t, check("https://www.openbible.info/geo/ancient/a6d9af3"), errNoAncientPlace)
}

func TestCheck_AncientPlaceSitesAreReal(t *testing.T) {
	check := func(site source.Site) error {
		return (&Sources{
			AncientPlaces: map[string]source.AncientPlace{
				"a957c5b": {ID: "a957c5b", Sites: []source.Site{site}},
				"a818a40": {ID: "a818a40"},
			},
			ModernPlaces: map[string]source.ModernPlace{"mc9a69d": {ID: "mc9a69d"}},
		}).Check()
	}

	require.NoError(t, check(source.Site{ID: "mc9a69d"}), "a modern place")
	require.NoError(t, check(source.Site{ID: "a818a40"}), "an ancient place")
	require.NoError(t, check(source.Site{Special: "not_a_place"}), "a label")

	require.ErrorIs(t, check(source.Site{ID: "missing"}), errNoSite, "a missing ID")
	require.ErrorIs(t, check(source.Site{}), errNoSite, "no ID or label")
}
