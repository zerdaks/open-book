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
