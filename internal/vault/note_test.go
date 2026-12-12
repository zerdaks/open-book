package vault

import (
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readFixture(t *testing.T, notePath string) Note {
	t.Helper()

	contents, err := fs.ReadFile(os.DirFS("testdata/vault"), notePath)
	require.NoError(t, err)

	note, err := ParseNote(notePath, contents)
	require.NoError(t, err)

	return note
}

// a person note has its properties and the links in them, and no verses.
func TestParseNote_Person(t *testing.T) {
	note := readFixture(t, "people/abraham.md")

	assert.Equal(t, "abraham", note.Name)
	assert.False(t, note.IsChapter())
	assert.Equal(t, "person", note.Properties["instance_of"])
	assert.Equal(t, []any{"Abraham", "Abram"}, note.Properties["aliases"])
	assert.Equal(t, "Q9181", note.Properties["wikidata"])
	assert.Empty(t, note.Verses)
	assert.Equal(t, []Link{
		{Target: "terah", In: InProperty, Property: "father"},
		{Target: "hebrews", In: InProperty, Property: "member_of"},
		{Target: "haran-son-of-terah", In: InProperty, Property: "sibling"},
		{Target: "sarah", In: InProperty, Property: "spouse"},
	}, note.Links)
}

// numbers, years and coordinates keep their types.
func TestParseNote_TypedValues(t *testing.T) {
	place := readFixture(t, "places/haran-city.md")
	assert.Equal(t, []any{36.8667, 39.0333}, place.Properties["coordinate_location"])

	period := readFixture(t, "periods/patriarchal-age.md")
	assert.Equal(t, -2166, period.Properties["start_time"])
}

// a verse link keeps its block and display text.
func TestParseNote_VerseLinkInProperty(t *testing.T) {
	note := readFixture(t, "events/abrahams-journey-to-canaan.md")

	assert.Contains(t, note.Links, Link{
		Target: "genesis-12", Block: "v1", Text: "Genesis 12:1–5",
		In: InProperty, Property: "verses",
	})
}

// a chapter note has one verse per paragraph, without its number or block ID.
func TestParseNote_ChapterVerses(t *testing.T) {
	note := readFixture(t, "bible/genesis/genesis-12.md")

	assert.True(t, note.IsChapter())
	require.Len(t, note.Verses, 5)

	for i, verse := range note.Verses {
		assert.Equal(t, i+1, verse.Number)
		assert.Equal(t, VerseBlockID(i+1), "^"+verse.BlockID)
	}

	assert.Equal(t,
		"I will make you into a great nation, and I will bless you; I will make your name great, so that you will be a blessing.",
		note.Verses[1].Text)
}

// links in a verse carry the verse's number, in the order they appear.
func TestParseNote_ChapterVerseLinks(t *testing.T) {
	note := readFixture(t, "bible/genesis/genesis-12.md")

	var verse4 []Link

	for _, link := range note.Links {
		if link.In == InVerse && link.Verse == 4 {
			verse4 = append(verse4, link)
		}
	}

	assert.Equal(t, []Link{
		{Target: "abraham", Text: "Abram", In: InVerse, Verse: 4},
		{Target: "lot", Text: "Lot", In: InVerse, Verse: 4},
		{Target: "abraham", Text: "Abram", In: InVerse, Verse: 4},
		{Target: "haran-city", Text: "Haran", In: InVerse, Verse: 4},
	}, verse4)
}

// cross-references carry the verse they start from and their score.
func TestParseNote_CrossReferences(t *testing.T) {
	note := readFixture(t, "bible/genesis/genesis-12.md")

	var crossReferences []Link

	for _, link := range note.Links {
		if link.In == InCrossReferences {
			crossReferences = append(crossReferences, link)
		}
	}

	assert.Equal(t, []Link{
		{Target: "acts-7", Block: "v2", Text: "Acts 7:2–3", In: InCrossReferences, Score: "31", Verse: 1},
		{Target: "hebrews-11", Block: "v8", Text: "Hebrews 11:8", In: InCrossReferences, Score: "24", Verse: 1},
		{Target: "galatians-3", Block: "v8", Text: "Galatians 3:8", In: InCrossReferences, Score: "-2", Verse: 3},
	}, crossReferences)
}

// a verse without a number or block ID is still read, so a check can report it.
func TestParseNote_MalformedVerse(t *testing.T) {
	note, err := ParseNote("bible/genesis/genesis-1.md", []byte("---\naliases:\n  - Genesis 1\n---\n\nIn the beginning\n\n2 And the earth ^v3\n"))
	require.NoError(t, err)

	assert.Equal(t, []Verse{
		{Text: "In the beginning"},
		{Number: 2, BlockID: "v3", Text: "And the earth"},
	}, note.Verses)
}

// links in the body of a note that is not a chapter are found too.
func TestParseNote_BodyLinks(t *testing.T) {
	note, err := ParseNote("people/lot.md", []byte("---\ninstance_of: person\n---\n\nNephew of [[abraham|Abram]].\n"))
	require.NoError(t, err)

	assert.Equal(t, []Link{{Target: "abraham", Text: "Abram", In: InBody}}, note.Links)
}

// Windows line endings and empty front matter are read.
func TestParseNote_LineEndingsAndEmptyFrontMatter(t *testing.T) {
	note, err := ParseNote("people/lot.md", []byte("---\r\naliases:\r\n  - Lot\r\n---\r\n"))
	require.NoError(t, err)
	assert.Equal(t, []any{"Lot"}, note.Properties["aliases"])

	note, err = ParseNote("people/lot.md", []byte("---\n---\nbody\n"))
	require.NoError(t, err)
	assert.Empty(t, note.Properties)
}

// a note without front matter, or with invalid YAML, is an error naming the note.
func TestParseNote_Errors(t *testing.T) {
	_, err := ParseNote("people/lot.md", []byte("no front matter\n"))
	require.ErrorIs(t, err, errNoFrontMatter)
	assert.Contains(t, err.Error(), "people/lot.md")

	_, err = ParseNote("people/lot.md", []byte("---\naliases: [unclosed\n---\n"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "people/lot.md: front matter")
}

// every note of the fixture vault is read, sorted by path.
func TestReadVault(t *testing.T) {
	notes, err := ReadVault(os.DirFS("testdata/vault"))
	require.NoError(t, err)

	paths := make([]string, 0, len(notes))
	for _, note := range notes {
		paths = append(paths, note.Path)
	}

	assert.Equal(t, []string{
		"bible/genesis/genesis-12.md",
		"events/abrahams-journey-to-canaan.md",
		"events/journey-from-haran-to-canaan.md",
		"events/journey-from-ur-to-haran.md",
		"groups/hebrews.md",
		"people/abraham.md",
		"people/haran-son-of-terah.md",
		"people/isaac.md",
		"people/sarah.md",
		"people/terah.md",
		"periods/patriarchal-age.md",
		"places/haran-city.md",
	}, paths)
}

// every link form Obsidian can write is read, so a check can report the ones
// the conventions do not use.
func TestParseNote_EveryLinkForm(t *testing.T) {
	body := "---\ninstance_of: person\n---\n\n" +
		"[[abraham]] [[abraham|Abram]] [[genesis-12#^v1]] [[genesis-12#Cross-references|refs]]\n\n" +
		"![[map.png]] [Wikipedia](https://en.wikipedia.org/wiki/Lot) ![photo](lot.jpg) <https://example.com>\n"

	note, err := ParseNote("people/lot.md", []byte(body))
	require.NoError(t, err)

	assert.Equal(t, []Link{
		{Form: Wikilink, Target: "abraham", In: InBody},
		{Form: Wikilink, Target: "abraham", Text: "Abram", In: InBody},
		{Form: Wikilink, Target: "genesis-12", Block: "v1", In: InBody},
		{Form: Wikilink, Target: "genesis-12", Heading: "Cross-references", Text: "refs", In: InBody},
		{Form: Embed, Target: "map.png", In: InBody},
		{Form: MarkdownLink, Target: "https://en.wikipedia.org/wiki/Lot", Text: "Wikipedia", In: InBody},
		{Form: MarkdownLink, Target: "lot.jpg", Text: "photo", In: InBody},
		{Form: MarkdownLink, Target: "https://example.com", In: InBody},
	}, note.Links)
}

// tags in the body are read; tags in the tags property stay a property.
func TestParseNote_Tags(t *testing.T) {
	note, err := ParseNote("people/lot.md", []byte("---\ntags:\n  - family\n---\n\nSee #prophecy and #end-times/katechon.\n"))
	require.NoError(t, err)

	assert.Equal(t, []string{"prophecy", "end-times/katechon"}, note.Tags)
	assert.Equal(t, []any{"family"}, note.Properties["tags"])
}

// links and tags inside code are text, as Obsidian shows them.
func TestParseNote_CodeIsNotParsed(t *testing.T) {
	note, err := ParseNote("people/lot.md", []byte("---\n---\n\n`[[abraham]] #tag`\n\n```\n[[sarah]]\n```\n"))
	require.NoError(t, err)

	assert.Empty(t, note.Links)
	assert.Empty(t, note.Tags)
}

// a chapter's own headings other than cross-references end its verses.
func TestParseNote_ChapterOtherHeading(t *testing.T) {
	note, err := ParseNote("bible/genesis/genesis-1.md", []byte("---\n---\n\n1 In the beginning ^v1\n\n## Notes\n\nSee [[adam]].\n"))
	require.NoError(t, err)

	assert.Len(t, note.Verses, 1)
	assert.Equal(t, []Link{{Target: "adam", In: InBody}}, note.Links)
}
