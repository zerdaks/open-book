package vault

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the fixture vault follows the conventions, so every rule passes on it.
func TestCheck_FixtureVaultPasses(t *testing.T) {
	notes, err := ReadVault(os.DirFS("testdata/vault"))
	require.NoError(t, err)

	assert.Empty(t, Check(notes))
}

// noteFile returns a note with the given front matter lines and body.
func noteFile(frontMatter, body string) string {
	return "---\n" + frontMatter + "---\n" + body
}

// personNote returns a valid person note named name, plus extra front matter.
func personNote(name, extra string) string {
	return noteFile("aliases:\n  - "+name+"\ninstance_of: person\nsources:\n  - TIPNR\n"+extra, "")
}

// chapterNote returns a valid Genesis 1 chapter note with the given body.
func chapterNote(body string) string {
	return noteFile("aliases:\n  - Genesis 1\n", body)
}

// check reads a small vault and returns its problems as "path: message".
func check(t *testing.T, files map[string]string) []string {
	t.Helper()

	fsys := fstest.MapFS{}
	for name, contents := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(contents)}
	}

	notes, err := ReadVault(fsys)
	require.NoError(t, err)

	found := Check(notes)
	problems := make([]string, 0, len(found))

	for _, p := range found {
		problems = append(problems, p.String())
	}

	return problems
}

// a note missing a required property is reported, once per property.
func TestCheck_MissingRequiredProperties(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{"people/lot.md": personNote("Lot", "")}))

	assert.Equal(t, []string{
		`people/lot.md: missing required property "aliases"`,
		`people/lot.md: missing required property "instance_of"`,
		`people/lot.md: missing required property "sources"`,
	}, check(t, map[string]string{"people/lot.md": noteFile("sources: []\n", "")}))

	assert.Equal(t, []string{
		`bible/genesis/genesis-1.md: missing required property "aliases"`,
	}, check(t, map[string]string{"bible/genesis/genesis-1.md": noteFile("", "1 In the beginning ^v1\n")}))
}

// instance_of must match the folder the note is in.
func TestCheck_InstanceOfMatchesFolder(t *testing.T) {
	assert.Equal(t, []string{
		`places/lot.md: instance_of is "person", but the note is in the folder for place notes`,
	}, check(t, map[string]string{"places/lot.md": personNote("Lot", "")}))
}

// a property not in the table, or stored in the wrong type of note, is reported.
func TestCheck_UnknownProperties(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{"people/lot.md": personNote("Lot", "tipnr_id: Lot@Gen.1.1\n")}))

	assert.Equal(t, []string{
		`people/lot.md: property "located_in" is not stored in a person note`,
		`people/lot.md: unknown property "nickname"`,
	}, check(t, map[string]string{"people/lot.md": personNote("Lot", "nickname: Lottie\nlocated_in: \"[[sodom]]\"\n")}))

	assert.Equal(t, []string{
		`bible/genesis/genesis-1.md: property "sources" is not stored in a chapter note`,
	}, check(t, map[string]string{"bible/genesis/genesis-1.md": noteFile("aliases:\n  - Genesis 1\nsources:\n  - TIPNR\n", "1 In the beginning ^v1\n")}))
}

// an inverse relationship stored in a note is reported.
func TestCheck_StoredInverses(t *testing.T) {
	assert.Equal(t, []string{
		`people/terah.md: "children" is the inverse of father and mother: it is derived, never stored`,
	}, check(t, map[string]string{"people/terah.md": personNote("Terah", "children:\n  - \"[[abraham]]\"\n")}))
}

// spouses must list each other; a spouse not yet imported is not checked.
// a place said to be the same as another must be listed back.
func TestCheck_SameAs(t *testing.T) {
	place := func(name, extra string) string {
		return noteFile("aliases:\n  - "+name+"\ninstance_of: place\nsources:\n  - TIPNR\n"+extra, "")
	}

	assert.Empty(t, check(t, map[string]string{
		"places/shinar.md":  place("Shinar", "said_to_be_the_same_as:\n  - \"[[babylon]]\"\n"),
		"places/babylon.md": place("Babylon", "said_to_be_the_same_as:\n  - \"[[shinar]]\"\n"),
	}))

	assert.Equal(t, []string{
		`places/shinar.md: said_to_be_the_same_as "babylon" does not list "shinar" as said_to_be_the_same_as`,
	}, check(t, map[string]string{
		"places/shinar.md":  place("Shinar", "said_to_be_the_same_as:\n  - \"[[babylon]]\"\n"),
		"places/babylon.md": place("Babylon", ""),
	}))
}

func TestCheck_Spouses(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"people/abraham.md": personNote("Abraham", "spouse:\n  - \"[[sarah]]\"\n"),
		"people/sarah.md":   personNote("Sarah", "spouse:\n  - \"[[abraham]]\"\n"),
		"people/isaac.md":   personNote("Isaac", "spouse:\n  - \"[[rebekah]]\"\n"),
	}))

	assert.Equal(t, []string{
		`people/abraham.md: spouse "sarah" does not list "abraham" as spouse`,
	}, check(t, map[string]string{
		"people/abraham.md": personNote("Abraham", "spouse:\n  - \"[[sarah]]\"\n"),
		"people/sarah.md":   personNote("Sarah", ""),
	}))
}

// siblings must list each other, as spouses do.
func TestCheck_Siblings(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"people/chelub.md": personNote("Chelub", "sibling:\n  - \"[[shuhah]]\"\n"),
		"people/shuhah.md": personNote("Shuhah", "sibling:\n  - \"[[chelub]]\"\n"),
	}))

	assert.Equal(t, []string{
		`people/chelub.md: sibling "shuhah" does not list "chelub" as sibling`,
	}, check(t, map[string]string{
		"people/chelub.md": personNote("Chelub", "sibling:\n  - \"[[shuhah]]\"\n"),
		"people/shuhah.md": personNote("Shuhah", ""),
	}))
}

// two notes with one name are both reported, even in different folders.
func TestCheck_DuplicateNames(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{"people/haran.md": personNote("Haran", "")}))

	problems := check(t, map[string]string{
		"people/haran.md": personNote("Haran", ""),
		"places/haran.md": noteFile("aliases:\n  - Haran\ninstance_of: place\nsources:\n  - TIPNR\n", ""),
	})
	assert.Equal(t, []string{
		`people/haran.md: name "haran" is shared by people/haran.md, places/haran.md`,
		`places/haran.md: name "haran" is shared by people/haran.md, places/haran.md`,
	}, problems)
}

// file and folder names must be slugs, in one of the vault's folders.
func TestCheck_NamesAndFolders(t *testing.T) {
	assert.Equal(t, []string{
		`bible/Genesis/Genesis 1.md: "Genesis" is not a slug: use lowercase letters, digits and single hyphens`,
		`bible/Genesis/Genesis 1.md: "Genesis 1" is not a slug: use lowercase letters, digits and single hyphens`,
		`notes/lot.md: is outside the vault's folders (bible/, borders/, events/, groups/, people/, periods/, places/)`,
	}, check(t, map[string]string{
		"bible/Genesis/Genesis 1.md": chapterNote("1 In the beginning ^v1\n"),
		"notes/lot.md":               personNote("Lot", ""),
	}))
}

// verses must be numbered from 1 and end with their own block ID.
func TestCheck_MalformedVerses(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"bible/genesis/genesis-1.md": chapterNote("1 In the beginning ^v1\n\n2 And the earth ^v2\n"),
	}))

	assert.Equal(t, []string{
		`bible/genesis/genesis-1.md: verse paragraph 1 does not start with a verse number`,
		`bible/genesis/genesis-1.md: verse 2 ends with block ID "^v3", not "^v2"`,
		`bible/genesis/genesis-1.md: verse paragraph 3 starts with 4, not 3`,
		`bible/genesis/genesis-1.md: verse 3 ends with block ID "(none)", not "^v3"`,
	}, check(t, map[string]string{
		"bible/genesis/genesis-1.md": chapterNote("In the beginning ^v1\n\n2 And the earth ^v3\n\n4 And God said\n"),
	}))

	assert.Equal(t, []string{
		`bible/genesis/genesis-1.md: chapter has no verses`,
	}, check(t, map[string]string{"bible/genesis/genesis-1.md": chapterNote("")}))
}

// a link to a verse must name a verse the chapter has, if it is imported.
func TestCheck_LinksToMissingVerses(t *testing.T) {
	genesis1 := chapterNote("1 In the beginning ^v1\n")

	assert.Empty(t, check(t, map[string]string{
		"bible/genesis/genesis-1.md": genesis1,
		"people/adam.md":             personNote("Adam", "") + "See [[genesis-1#^v1|Genesis 1:1]] and [[genesis-2#^v7|Genesis 2:7]].\n",
	}))

	assert.Equal(t, []string{
		`people/adam.md: link to "genesis-1#^v9": bible/genesis/genesis-1.md has no block ^v9`,
	}, check(t, map[string]string{
		"bible/genesis/genesis-1.md": genesis1,
		"people/adam.md":             personNote("Adam", "") + "See [[genesis-1#^v9|Genesis 1:9]].\n",
	}))
}

// link and tag forms the conventions do not use are reported, as are links in
// text without display text.
func TestCheck_LinkAndTagForms(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"people/lot.md": personNote("Lot", "father: \"[[haran]]\"\n") + "Nephew of [[abraham|Abraham]].\n",
	}))

	assert.Equal(t, []string{
		`people/lot.md: embed of "map.png": the conventions use links, not embeds`,
		`people/lot.md: Markdown link to "https://example.com": the conventions use wikilinks`,
		`people/lot.md: link to heading "Notes" of "abraham": link to a note or a verse`,
		`people/lot.md: link to "abraham" has no display text`,
		`people/lot.md: tag #family: the conventions do not use tags`,
	}, check(t, map[string]string{
		"people/lot.md": personNote("Lot", "") +
			"![[map.png]] [site](https://example.com) [[abraham#Notes|notes]] [[abraham]] #family\n",
	}))
}

// an event has a point_in_time, or a start_time and an end_time; a place has
// coordinates and their confidence together.
func TestCheck_Pairs(t *testing.T) {
	event := func(extra string) string {
		return noteFile("aliases:\n  - Flood\ninstance_of: event\nverses:\n  - \"[[genesis-7#^v11|Genesis 7:11]]\"\nsources:\n  - TIPNR\n"+extra+"chronology: traditional\n", "")
	}
	place := func(extra string) string {
		return noteFile("aliases:\n  - Ur\ninstance_of: place\n"+extra+"sources:\n  - TIPNR\n", "")
	}

	for file, want := range map[string]map[string]string{
		"events/flood.md": {
			"point_in_time: -2348\n":                  "",
			"start_time: -2348\nend_time: -2347\n":    "",
			"start_time: -2348\n":                     "has start_time, so it needs end_time",
			"point_in_time: -2348\nend_time: -2347\n": "has point_in_time, so it cannot have start_time or end_time",
		},
		"places/ur.md": {
			"place_type: [region]\ncoordinate_location: [30.96, 46.1]\ncoordinate_confidence: 500\n": "",
			"coordinate_location: [30.96, 46.1]\ncoordinate_confidence: 500\n":                       "has coordinate_location, so it needs place_type",
			"coordinate_location: []\n":                                  "",
			"place_type: [region]\ncoordinate_location: [30.96, 46.1]\n": "has coordinate_location, so it needs coordinate_confidence",
			"coordinate_confidence: 500\n":                               "has coordinate_confidence, so it needs coordinate_location",
			"coordinate_location: []\ncoordinate_confidence: 500\n":      "has coordinate_confidence, so it cannot have an empty coordinate_location",
		},
	} {
		for extra, problem := range want {
			content := place(extra)
			if file == "events/flood.md" {
				content = event(extra)
			}

			got := check(t, map[string]string{file: content})
			if problem == "" {
				assert.Empty(t, got, extra)
			} else {
				assert.Contains(t, got, file+": "+problem, extra)
			}
		}
	}
}

// a date must be labelled with its chronology, and only a date.
func TestCheck_Chronology(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"people/lot.md": personNote("Lot", "date_of_birth: -1990\nchronology: traditional\n"),
	}))

	for extra, want := range map[string]string{
		"date_of_death: -1890\n":                     "has date_of_death, so it needs chronology",
		"date_of_birth: -1990\nchronology: modern\n": `"chronology" must be "traditional"`,
		"chronology: traditional\n":                  "has chronology, so it needs date_of_birth or date_of_death",
	} {
		assert.Equal(t, []string{"people/lot.md: " + want}, check(t, map[string]string{"people/lot.md": personNote("Lot", extra)}))
	}
}

// an event or period cannot be dated before the one it follows.
func TestCheck_Follows(t *testing.T) {
	problems := check(t, map[string]string{
		"periods/flood.md": "---\naliases:\n  - Flood\ninstance_of: period\nstart_time: -2348\nend_time: -2347\n" +
			"chronology: traditional\nsources:\n  - TIPNR\n---\n",
		"periods/babel.md": "---\naliases:\n  - Babel\ninstance_of: period\nfollows: \"[[flood]]\"\npoint_in_time: -2400\n" +
			"chronology: traditional\nsources:\n  - TIPNR\n---\n",
	})

	assert.Equal(t, []string{`periods/babel.md: is dated -2400, before "flood" in -2348, which it follows`}, problems)
}

// a period, like an event, can have participants.
func TestCheck_PeriodParticipant(t *testing.T) {
	problems := check(t, map[string]string{
		"people/abraham.md": personNote("Abraham", ""),
		"periods/lifetime-of-abraham.md": "---\naliases:\n  - Lifetime of Abraham\ninstance_of: period\n" +
			"participant:\n  - \"[[abraham]]\"\nsources:\n  - Theographic Bible Metadata\n---\n",
	})

	assert.Empty(t, problems)
}

// a cross-reference must be followed by its score, which can be negative.
func TestCheck_Scores(t *testing.T) {
	body := "1 In the beginning ^v1\n\n## Cross-references\n\n- Verse 1: [[john-1#^v1|John 1:1]] (24), [[job-38#^v4|Job 38:4]]"

	assert.Empty(t, check(t, map[string]string{"bible/genesis/genesis-1.md": chapterNote(body + " (-2)\n")}))

	assert.Equal(t, []string{
		`bible/genesis/genesis-1.md: cross-reference to "job-38#^v4" has no score after it, such as (24)`,
	}, check(t, map[string]string{"bible/genesis/genesis-1.md": chapterNote(body + "\n")}))
}

// a cross-reference row must name its verse.
func TestCheck_CrossReferenceRows(t *testing.T) {
	assert.Equal(t, []string{
		`bible/genesis/genesis-1.md: cross-reference to "john-1#^v1" is in a row that does not start with "Verse N:"`,
	}, check(t, map[string]string{
		"bible/genesis/genesis-1.md": chapterNote("1 In the beginning ^v1\n\n## Cross-references\n\n- Verse one: [[john-1#^v1|John 1:1]] (24)\n"),
	}))
}

// each property's value must have the form the schema gives it.
func TestCheck_PropertyValues(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"people/abraham.md": personNote("Abraham", "father: \"[[terah]]\"\nmember_of:\n  - \"[[hebrews]]\"\n"+
			"date_of_birth: -2166\nchronology: traditional\ncertainty: possible\nwikidata: Q9181\ntipnr_id: Abraham@Gen.1.1\n"),
		"places/haran.md": noteFile("aliases:\n  - Haran\ninstance_of: place\nsources:\n  - TIPNR\nplace_type:\n  - settlement\n"+
			"coordinate_location: [36.8667, 39]\ncoordinate_confidence: 922\n", ""),
		"places/ur.md": noteFile("aliases:\n  - Ur\ninstance_of: place\nsources:\n  - TIPNR\ncoordinate_location: []\n", ""),
	}))

	assert.Equal(t, []string{
		`people/abraham.md: "certainty" must be "probable" or "possible"`,
		`people/abraham.md: "date_of_birth" must be a year other than 0, such as -2166`,
		`people/abraham.md: "father" must be a link, such as "[[terah]]"`,
		`people/abraham.md: "member_of" must be a list of different links, such as - "[[hebrews]]"`,
		`people/abraham.md: "spouse" must be a list of different links, such as - "[[hebrews]]"`,
		`people/abraham.md: "wikidata" must be an item ID, such as Q9181`,
	}, check(t, map[string]string{
		"people/abraham.md": personNote("Abraham", "father: Terah\nmember_of: \"[[hebrews]]\"\nspouse:\n  - Sarah\n"+
			"date_of_birth: 2166 BC\nchronology: traditional\ncertainty: likely\nwikidata: 9181\n"),
	}))

	assert.Equal(t, []string{
		`places/haran.md: "coordinate_confidence" must be a whole number from 0 to 1000`,
		`places/haran.md: "coordinate_location" must be a latitude and a longitude, such as [36.8667, 39.0333], or [] for a place with no site`,
		`places/haran.md: "place_type" must be a list of OpenBible.info's place types without repeats, such as [region]`,
		`places/haran.md: "sources" must be a list of text without repeats`,
	}, check(t, map[string]string{
		"places/haran.md": noteFile("aliases:\n  - Haran\ninstance_of: place\nsources: TIPNR\nplace_type: settlement\n"+
			"coordinate_location: 36.8667, 39.0333\ncoordinate_confidence: 1200\n", ""),
	}))
}

// verse_count is a whole number above 0, stored only in a person or place note.
func TestCheck_VerseCount(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"people/lot.md": personNote("Lot", "verse_count: 33\n"),
		"places/ur.md":  noteFile("aliases:\n  - Ur\ninstance_of: place\nsources:\n  - TIPNR\nverse_count: 4\n", ""),
	}))

	for _, value := range []string{"0", "-3", "many", "2.5"} {
		assert.Equal(t, []string{
			`people/lot.md: "verse_count" must be a whole number above 0`,
		}, check(t, map[string]string{"people/lot.md": personNote("Lot", "verse_count: "+value+"\n")}), value)
	}

	assert.Equal(t, []string{
		`events/flood.md: property "verse_count" is not stored in a event note`,
	}, check(t, map[string]string{
		"events/flood.md": noteFile("aliases:\n  - Flood\ninstance_of: event\nverses:\n  - \"[[genesis-7#^v11|Genesis 7:11]]\"\nsources:\n  - TIPNR\nverse_count: 4\n", ""),
	}))
}

// borderNote returns a border note of Canaan with the given properties in
// place of its own.
func borderNote(borderOf, borderPlaces, style, verses string) string {
	return noteFile("aliases:\n  - Canaan (Genesis 10:19)\ninstance_of: border\nborder_of: "+borderOf+"\nborder_places:"+borderPlaces+
		"\nstyle: "+style+"\nverses:"+verses+"\nsources:\n  - Berean Standard Bible\n", "")
}

// a border note stores its region, places, style and verses in their forms.
func TestCheck_BorderProperties(t *testing.T) {
	const (
		region = `"[[canaan]]"`
		places = "\n  - \"[[sidon]]\"\n  - \"[[gerar]]\"\n  - \"[[gaza]]\""
		verses = "\n  - \"[[genesis-10#^v19|Genesis 10:19]]\""
	)

	valid := withPlaces("canaan", "sidon", "gerar", "gaza")
	valid["borders/canaan-genesis-10-19.md"] = borderNote(region, places, "1", verses)
	assert.Empty(t, check(t, valid))

	for _, c := range []struct{ borderOf, borderPlaces, style, verses, problem string }{
		{"Canaan", places, "1", verses, `"border_of" must be a link, such as "[[terah]]"`},
		{region, ` "[[sidon]]"`, "1", verses, `"border_places" must be three or more links, such as - "[[sidon]]"`},
		{region, "\n  - Sidon", "1", verses, `"border_places" must be three or more links, such as - "[[sidon]]"`},
		{region, places, "0", verses, `"style" must be a whole number above 0`},
		{region, places, "dashed", verses, `"style" must be a whole number above 0`},
		{region, places, "1", " Genesis 10:19", `"verses" must be a list of different links to verses, such as - "[[genesis-12#^v1|Genesis 12:1]]"`},
	} {
		files := withPlaces("canaan", "sidon", "gerar", "gaza")
		files["borders/canaan-genesis-10-19.md"] = borderNote(c.borderOf, c.borderPlaces, c.style, c.verses)

		assert.Contains(t, check(t, files), "borders/canaan-genesis-10-19.md: "+c.problem, c.problem)
	}

	assert.Equal(t, []string{
		`borders/canaan-genesis-10-19.md: missing required property "border_of"`,
		`borders/canaan-genesis-10-19.md: missing required property "border_places"`,
		`borders/canaan-genesis-10-19.md: missing required property "instance_of"`,
		`borders/canaan-genesis-10-19.md: missing required property "style"`,
		`borders/canaan-genesis-10-19.md: missing required property "verses"`,
	}, check(t, map[string]string{
		"borders/canaan-genesis-10-19.md": noteFile("aliases:\n  - Canaan (Genesis 10:19)\nsources:\n  - Berean Standard Bible\n", ""),
	}))

	wrongType := withPlaces("canaan", "sidon", "gerar", "gaza")
	wrongType["borders/canaan-genesis-10-19.md"] = strings.Replace(
		borderNote(region, places, "1", verses), "instance_of: border", "instance_of: event", 1)
	assert.Equal(t, []string{
		`borders/canaan-genesis-10-19.md: instance_of is "event", but the note is in the folder for border notes`,
	}, check(t, wrongType))

	assert.Equal(t, []string{
		`events/flood.md: property "style" is not stored in a event note`,
	}, check(t, map[string]string{
		"events/flood.md": noteFile("aliases:\n  - Flood\ninstance_of: event\nverses:\n  - \"[[genesis-7#^v11|Genesis 7:11]]\"\nsources:\n  - TIPNR\nstyle: 1\n", ""),
	}))
}

// withPlaces returns a vault holding a valid place note for each name.
func withPlaces(names ...string) map[string]string {
	files := map[string]string{}
	for _, name := range names {
		files["places/"+name+".md"] = noteFile("aliases:\n  - "+name+"\ninstance_of: place\nsources:\n  - TIPNR\n", "")
	}

	return files
}

// placeLinks returns a border_places value linking each name.
func placeLinks(names ...string) string {
	var value strings.Builder
	for _, name := range names {
		value.WriteString("\n  - \"[[" + name + "]]\"")
	}

	return value.String()
}

// a border's region and places must have notes, and it must name three places.
func TestCheck_Border(t *testing.T) {
	const verses = "\n  - \"[[genesis-10#^v19|Genesis 10:19]]\""

	for _, c := range []struct {
		name, region string
		places       []string
		problems     []string
	}{
		{"missing region", "lebanon", []string{"sidon", "gerar", "gaza"}, []string{`border_of "lebanon" has no note`}},
		{"missing place", "canaan", []string{"sidon", "lasha", "gaza"}, []string{`border_places "lasha" has no note`}},
		{"two places", "canaan", []string{"sidon", "gaza"}, []string{`"border_places" must be three or more links, such as - "[[sidon]]"`}},
	} {
		files := withPlaces("canaan", "sidon", "gerar", "gaza")
		files["borders/canaan-genesis-10-19.md"] = borderNote(`"[[`+c.region+`]]"`, placeLinks(c.places...), "1", verses)

		var want []string
		for _, p := range c.problems {
			want = append(want, "borders/canaan-genesis-10-19.md: "+p)
		}

		assert.Equal(t, want, check(t, files), c.name)
	}
}

// two borders of one region cannot share a style; borders of different
// regions can.
func TestCheck_BorderStyles(t *testing.T) {
	const verses = "\n  - \"[[genesis-10#^v19|Genesis 10:19]]\""

	places := placeLinks("sidon", "gerar", "gaza")
	files := withPlaces("canaan", "judah", "sidon", "gerar", "gaza")
	files["borders/canaan-genesis-10-19.md"] = borderNote(`"[[canaan]]"`, places, "1", verses)
	files["borders/canaan-numbers-34-2.md"] = borderNote(`"[[canaan]]"`, places, "2", verses)
	files["borders/judah-joshua-15-1.md"] = borderNote(`"[[judah]]"`, places, "1", verses)
	assert.Empty(t, check(t, files))

	files["borders/canaan-numbers-34-2.md"] = borderNote(`"[[canaan]]"`, places, "1", verses)
	assert.Equal(t, []string{
		`borders/canaan-genesis-10-19.md: style 1 is also used by canaan-numbers-34-2, another border of [[canaan]]`,
		`borders/canaan-numbers-34-2.md: style 1 is also used by canaan-genesis-10-19, another border of [[canaan]]`,
	}, check(t, files))
}

// a highlight must be closed, hold words and take in whole links.
func TestCheck_Highlights(t *testing.T) {
	assert.Empty(t, check(t, map[string]string{
		"bible/genesis/genesis-1.md": chapterNote("1 ==In the== beginning ==[[adam|Adam]] was.== ^v1\n"),
	}))

	assert.Equal(t, []string{
		`bible/genesis/genesis-1.md: verse 1 has a highlight that is not closed`,
		`bible/genesis/genesis-1.md: verse 2 highlights "": start and end a highlight with a word`,
		`bible/genesis/genesis-1.md: verse 3 highlights "God ": start and end a highlight with a word`,
		`bible/genesis/genesis-1.md: verse 4 has a highlight inside a link: highlight the whole link`,
	}, check(t, map[string]string{
		"bible/genesis/genesis-1.md": chapterNote("1 In ==the beginning ^v1\n\n2 And ==== the earth ^v2\n\n" +
			"3 And ==God ==said ^v3\n\n4 And [[adam|==Adam==]] ^v4\n"),
	}))
}
