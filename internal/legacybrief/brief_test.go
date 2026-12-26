package legacybrief

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/library"
)

// excerpts loads the short excerpts of each source kept for the readers'
// tests: Genesis 12:1–5, 1 Samuel 1:1 and Psalm 3:1, with the records of
// Abraham and Haran.
func excerpts(t *testing.T) *library.Library {
	t.Helper()

	lib, err := library.Load(os.DirFS("../library/testdata"), nil)
	require.NoError(t, err)

	return lib
}

func gather(t *testing.T, slug string) Brief {
	t.Helper()

	book, chapter, err := ParseChapter(slug)
	require.NoError(t, err)

	b, err := Gather(excerpts(t), book, chapter)
	require.NoError(t, err)

	return b
}

func TestParseChapter(t *testing.T) {
	for slug, want := range map[string]string{
		"genesis-12":        "Gen 12",
		"1-samuel-17":       "1Sam 17",
		"song-of-solomon-2": "Song 2",
		"psalm-23":          "Ps 23",
		"1-thessalonians-5": "1Thess 5",
	} {
		book, chapter, err := ParseChapter(slug)
		require.NoError(t, err, slug)
		assert.Equal(t, want, fmt.Sprintf("%s %d", book.OSIS, chapter), slug)
	}

	for _, bad := range []string{"genesis", "genesis-0", "genesis-x", "song-of-songs-2", "Genesis-12", "gen-12"} {
		_, _, err := ParseChapter(bad)
		assert.ErrorIs(t, err, errChapter, bad)
	}
}

// the brief holds every record the sources keep for the chapter's verses.
func TestGather(t *testing.T) {
	b := gather(t, "genesis-12")

	assert.Equal(t, "Genesis 12", b.Name)
	assert.Equal(t, "genesis-12", b.Slug)
	require.Len(t, b.Verses, 5)
	assert.Equal(t, 4, b.Verses[3].Number)
	assert.Equal(t, "So Abram departed, as the LORD had directed him, and Lot went with him. "+
		"Abram was seventy-five years old when he left Haran.", b.Verses[3].Text)

	abraham, haran := "Abraham@Gen.11.26-1Pe", "Haran@Gen.11.31-Act"
	assert.Equal(t, []Name{{Form: "Abram", ID: abraham}}, b.Verses[0].Names)
	assert.Equal(t, []Name{
		{Form: "Abram", Occurrence: 1, ID: abraham},
		{Form: "Abram", Occurrence: 2, ID: abraham},
		{Form: "Haran", ID: haran},
	}, b.Verses[3].Names)

	require.Len(t, b.TIPNR, 2)
	assert.Equal(t, abraham, b.TIPNR[0].ID)
	assert.Equal(t, haran, b.TIPNR[1].ID)

	// Theographic's record for Genesis 12:4 names Abraham, Lot and God and
	// the place Haran; only Abraham and Haran are in the excerpts.
	assert.Len(t, b.Verses[3].TheographicPeople, 3)
	require.Len(t, b.TheographicPeople, 1)
	assert.Equal(t, "abraham_58", b.TheographicPeople[0].Lookup)
	require.Len(t, b.TheographicPlaces, 1)
	assert.Equal(t, "haran_527", b.TheographicPlaces[0].Lookup)
	require.Len(t, b.TheographicEvents, 1)
	assert.Equal(t, "Abraham enters Canaan", b.TheographicEvents[0].Title)

	assert.Equal(t, []string{"a6d9af3"}, b.Verses[3].AncientPlaces)
	assert.Equal(t, []string{"a6d9af3"}, b.Verses[4].AncientPlaces)
	require.Len(t, b.AncientPlaces, 1)
	require.Len(t, b.ModernPlaces, 1)
	assert.Equal(t, "Harran", b.ModernPlaces[0].Name)
}

// cross-references come from the chapter's own verses, most votes first.
func TestGather_CrossReferences(t *testing.T) {
	b := gather(t, "genesis-12")

	require.Len(t, b.Verses[0].CrossReferences, 2)
	assert.Equal(t, 14, b.Verses[0].CrossReferences[0].Votes)
	assert.Equal(t, "Gen.15.7", b.Verses[0].CrossReferences[0].To.String())
	assert.Equal(t, 8, b.Verses[0].CrossReferences[1].Votes)

	for _, v := range b.Verses[1:] {
		assert.Empty(t, v.CrossReferences, "the excerpt has none for verse %d; Gen.1.1's is not Genesis 12's", v.Number)
	}
}

// a chapter no source records anything in gives its verses only.
func TestGather_VersesOnly(t *testing.T) {
	b := gather(t, "1-samuel-1")

	assert.Equal(t, "1 Samuel 1", b.Name)
	require.Len(t, b.Verses, 1)
	assert.Empty(t, b.Verses[0].Names)
	assert.Empty(t, b.TIPNR)
	assert.Empty(t, b.TheographicPeople)
	assert.Empty(t, b.AncientPlaces)
	assert.NotContains(t, b.Markdown(), "## TIPNR")
}

func TestGather_NoVerses(t *testing.T) {
	book, chapter, err := ParseChapter("genesis-13")
	require.NoError(t, err)

	_, err = Gather(excerpts(t), book, chapter)
	assert.ErrorIs(t, err, errNoVerses)
}

// a reference to a verse the Berean Standard Bible lacks stops the brief.
func TestGather_Unplaced(t *testing.T) {
	book, chapter, err := ParseChapter("genesis-12")
	require.NoError(t, err)

	gen := func(verse int) library.Ref { return library.Ref{Book: "Gen", Chapter: 12, Verse: verse} }

	for name, tc := range map[string]struct {
		add  func(*library.Library)
		want string
	}{
		"TIPNR": {func(lib *library.Library) {
			lib.TIPNR[0].Forms[0].Mentions = append(lib.TIPNR[0].Forms[0].Mentions, library.Mention{Ref: gen(9)})
		}, "TIPNR: Gen.12.9"},
		"Theographic": {func(lib *library.Library) {
			lib.TheographicVerses = append(lib.TheographicVerses, library.TheographicVerse{OSIS: "Gen.12.9"})
		}, "Theographic: Gen.12.9"},
		"geocoding": {func(lib *library.Library) {
			lib.AncientPlaces[0].Verses = append(lib.AncientPlaces[0].Verses, "Gen.12.9")
		}, "geocoding: Gen.12.9"},
		"cross-reference from": {func(lib *library.Library) {
			lib.CrossReferences = append(lib.CrossReferences, library.CrossReference{From: gen(9), To: gen(1), ToEnd: gen(1)})
		}, "cross-references: Gen.12.9"},
		"cross-reference to": {func(lib *library.Library) {
			lib.CrossReferences = append(lib.CrossReferences, library.CrossReference{From: gen(1), To: gen(2), ToEnd: gen(8)})
		}, "cross-references: Gen.12.8"},
	} {
		t.Run(name, func(t *testing.T) {
			lib := excerpts(t)
			tc.add(lib)

			_, err := Gather(lib, book, chapter)
			require.ErrorIs(t, err, errNotInBSB)
			assert.ErrorContains(t, err, tc.want)
		})
	}
}

// the same sources always give the same brief.
func TestMarkdown_SameOnEveryRun(t *testing.T) {
	first := gather(t, "genesis-12").Markdown()

	for range 5 {
		assert.Equal(t, first, gather(t, "genesis-12").Markdown())
	}
}

func TestMarkdown(t *testing.T) {
	md := gather(t, "genesis-12").Markdown()

	for _, want := range []string{
		"# Genesis 12\n",
		"### Verse 4\n\nSo Abram departed,",
		`- "Abram" (1st): Abraham@Gen.11.26-1Pe` + "\n" + `- "Abram" (2nd): Abraham@Gen.11.26-1Pe` + "\n",
		"Theographic places: haran_527 (recyuzIRhPm1IFEu0)\n",
		"- Ps.45.10-Ps.45.11 (8 votes)\n",
		"### Abraham@Gen.11.26-1Pe\n\n- kind: person\n",
		"- briefest: Son of Terah\n",
		"- siblings: Nahor@Gen.11.26-, Haran@Gen.11.26-, Sarah@Gen.11.29-1Pe\n",
		"- tribe: Early Patriarch\n",
		"- also called: Abram\n",
		"### Person abraham_58\n",
		"### Event Abraham enters Canaan\n",
		"### Haran (a6d9af3)\n",
		"- OpenBible.info place: a6d9af3\n",
		"- TIPNR: Haran@Gen.11.31\n- Wikidata: Q199547\n",
		"  - Harran (mc9a69d), Wikidata Q199547: confidence 922, longitude and latitude 39.032778,36.864444\n",
	} {
		assert.Contains(t, md, want)
	}
}

// a name TIPNR gives another entity anywhere in the Bible is listed with its
// record, and a name no other entity has is not.
func TestGather_SharedNames(t *testing.T) {
	lib := excerpts(t)
	lib.TIPNR = append(lib.TIPNR, library.TIPNREntity{
		ID: "Haran@Gen.11.26-", Kind: "person", Description: "Man living at the time of the Patriarchs",
	})

	book, chapter, err := ParseChapter("genesis-12")
	require.NoError(t, err)

	b, err := Gather(lib, book, chapter)
	require.NoError(t, err)

	require.Len(t, b.SharedNames["Haran@Gen.11.31-Act"], 1)
	assert.Equal(t, "Haran@Gen.11.26-", b.SharedNames["Haran@Gen.11.31-Act"][0].ID)
	assert.NotContains(t, b.SharedNames, "Abraham@Gen.11.26-1Pe")

	md := b.Markdown()
	assert.Contains(t, md, "- shares its name with: Haran@Gen.11.26- (Man living at the time of the Patriarchs)\n")
	assert.Equal(t, 1, strings.Count(md, "shares its name with"), "Abraham's name is not shared")
}
