package sources

import (
	"testing"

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
				{Chapter: matthew17, Number: 20, Text: "Because you have so little faith"},
				{Chapter: matthew17, Number: 21},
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
			BibleText: []source.Verse{{Chapter: matthew17, Number: 20}},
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
			BibleText:     []source.Verse{{Chapter: matthew17, Number: 20}},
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
			BibleText: []source.Verse{{Chapter: exodus7, Number: 10}},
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
