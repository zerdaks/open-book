package sources

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openTestdata opens one of the source excerpts in testdata.
func openTestdata(t *testing.T, name string) fs.File {
	t.Helper()

	f, err := os.DirFS("testdata").Open(name)
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })

	return f
}

func TestParseOSIS(t *testing.T) {
	ref, err := ParseOSIS("1Sam.17.4")
	require.NoError(t, err)
	assert.Equal(t, Ref{Book: "1Sam", Chapter: 17, Verse: 4}, ref)
	assert.Equal(t, "1Sam.17.4", ref.String())

	for _, bad := range []string{"Gen.12", "Genesis.12.4", "Gen.x.4", "Gen.12.0", "Gen.12.4.1"} {
		_, err := ParseOSIS(bad)
		assert.ErrorIs(t, err, errRef, bad)
	}
}

// every book has a code in each source, and no two books share one.
func TestBooks(t *testing.T) {
	assert.Len(t, Books, 66)
	assert.Len(t, byOSIS, 66)
	assert.Len(t, byBSB, 66)
	assert.Len(t, byTIPNR, 66)
}

// ReadBSB skips the header and reads every verse, whatever the book's name.
func TestReadBSB(t *testing.T) {
	verses, err := ReadBSB(openTestdata(t, "bsb.txt"))
	require.NoError(t, err)

	require.Len(t, verses, 7)
	assert.Equal(t, Ref{Book: "Gen", Chapter: 12, Verse: 1}, verses[0].Ref)
	assert.True(t, strings.HasPrefix(verses[0].Text, "Then the LORD said to Abram, “Leave your country,"))
	assert.Equal(t, "1Sam.1.1", verses[5].Ref.String())
	assert.Equal(t, "Ps.3.1", verses[6].Ref.String())
}

// a bad reference after the header is an error, not skipped.
func TestReadBSB_BadVerse(t *testing.T) {
	_, err := ReadBSB(strings.NewReader("Genesis 1:1\tIn the beginning\nGenesis one\tGod\n"))

	assert.ErrorContains(t, err, "bsb.txt line 2")
}

func TestReadTIPNR(t *testing.T) {
	entities, err := ReadTIPNR(openTestdata(t, "tipnr.txt"))
	require.NoError(t, err)
	require.Len(t, entities, 2)

	abraham := entities[0]
	assert.Equal(t, "Abraham@Gen.11.26-1Pe", abraham.ID)
	assert.Equal(t, "person", abraham.Kind)
	assert.Equal(t, "Man living at the time of the Patriarchs", abraham.Description)
	assert.Equal(t, "Son of Terah", abraham.Briefest)
	assert.Equal(t, "Early Patriarch", abraham.Tribe)
	assert.Equal(t, []Relation{
		{ID: "Nahor@Gen.11.26-"}, {ID: "Haran@Gen.11.26-"}, {ID: "Sarah@Gen.11.29-1Pe"},
	}, abraham.Siblings)
	assert.Equal(t, []Relation{{ID: "Terah@Gen.11.24-Luk"}}, abraham.Fathers)
	assert.Empty(t, abraham.Mothers)
	assert.Equal(t, []Relation{
		{ID: "Sarah@Gen.11.29-1Pe"}, {ID: "Hagar@Gen.16.1-Gal"}, {ID: "Keturah@Gen.25.1-1Ch"},
	}, abraham.Partners)
	assert.Contains(t, abraham.Offspring, Relation{ID: "Isaac@Gen.17.19-Jas"})

	require.Len(t, abraham.Forms, 3)

	abram := abraham.Forms[1]
	assert.Equal(t, "Named", abram.Significance)
	assert.Equal(t, "Abram", abram.Name)
	assert.Contains(t, abram.Mentions, Mention{Ref: Ref{Book: "Gen", Chapter: 12, Verse: 4}, Occurrence: 1})
	assert.Contains(t, abram.Mentions, Mention{Ref: Ref{Book: "Gen", Chapter: 12, Verse: 4}, Occurrence: 2})
	assert.Equal(t, "Greek", abraham.Forms[2].Significance)
	assert.Equal(t, Ref{Book: "Matt", Chapter: 1, Verse: 1}, abraham.Forms[2].Mentions[0].Ref)

	haran := entities[1]
	assert.Equal(t, "Haran@Gen.11.31-Act", haran.ID)
	assert.Equal(t, "place", haran.Kind)
	assert.Empty(t, haran.Fathers)
	require.Len(t, haran.Forms, 2)
	assert.Equal(t, "Haran", haran.Forms[0].Name, "the ESV's form, of \"Haran =ESV,KJV; Harran =NIV\"")
	assert.Contains(t, haran.Forms[0].Mentions, Mention{Ref: Ref{Book: "Gen", Chapter: 12, Verse: 5}})
}

// relations keep TIPNR's marks, a psalm title keeps verse 0, and what names
// no verse of the BSB is left out.
func TestReadTIPNR_MarksAndReferences(t *testing.T) {
	record := "$========== PERSON(s)\n" +
		"Zerah@Gen.38.30-Mat=H2226\tSon of Judah\tMahol@1Ki.4.31(a) + Tamar@Gen.38.6-Mat(?), Rahab@Jos.2.1-Jas(d?)\t\t\t\t>\n" +
		"– Named\tZerah@Gen.38.30-Mat\tH2226\tZerah =ESV\tGen.38.30; Psa.3.0; LXX.Est.3.1; etc\n"

	entities, err := ReadTIPNR(strings.NewReader(record))
	require.NoError(t, err)
	require.Len(t, entities, 1)

	assert.Equal(t, []Relation{{ID: "Mahol@1Ki.4.31", Marks: "a"}}, entities[0].Fathers)
	assert.Equal(t, []Relation{
		{ID: "Tamar@Gen.38.6-Mat", Marks: "?"}, {ID: "Rahab@Jos.2.1-Jas", Marks: "d?"},
	}, entities[0].Mothers)
	assert.Equal(t, []Mention{
		{Ref: Ref{Book: "Gen", Chapter: 38, Verse: 30}},
		{Ref: Ref{Book: "Ps", Chapter: 3, Verse: 0}},
	}, entities[0].Forms[0].Mentions)
	assert.Empty(t, entities[0].Tribe, "TIPNR's > marks an empty cell")
}

// TIPNR joins a few references with commas, with or without repeating the book
// and chapter.
func TestReadTIPNR_CommaJoinedReferences(t *testing.T) {
	record := "$========== PERSON(s)\n" +
		"Joshua@Exo.17.9-Heb=H3091\tLeader\t\t\t\t\t>\n" +
		"– Named\tJoshua@Exo.17.9-Heb\tH1954\tHoshea\tNum.13.8,16a; Exo.1.13, Exo.1.19\n"

	entities, err := ReadTIPNR(strings.NewReader(record))
	require.NoError(t, err)
	require.Len(t, entities, 1)

	assert.Equal(t, []Mention{
		{Ref: Ref{Book: "Num", Chapter: 13, Verse: 8}},
		{Ref: Ref{Book: "Num", Chapter: 13, Verse: 16}, Occurrence: 1},
		{Ref: Ref{Book: "Exod", Chapter: 1, Verse: 13}},
		{Ref: Ref{Book: "Exod", Chapter: 1, Verse: 19}},
	}, entities[0].Forms[0].Mentions)
}

// what cannot be read is an error, not skipped.
func TestReadTIPNR_Unreadable(t *testing.T) {
	const form = "– Named\tTerah@Gen.11.24-Luk\tH8646\tTerah\t"

	for name, tc := range map[string]struct{ parents, form, want string }{
		"unknown book":        {"", form + "Gen.11.24; Foo.1.1", `line 3: not a verse reference: unknown book in "Foo.1.1"`},
		"verse with no book":  {"", form + "Gen.11.24; 26", `line 3: not a verse reference: "26"`},
		"form with no verses": {"", "– Named\tTerah@Gen.11.24-Luk", "line 3: not a form of a name"},
		"relation with no ID": {"Nahor", form + "Gen.11.24", `line 2: not a relation: "Nahor"`},
		"unknown mark":        {"Nahor@Gen.11.22-Luk(x)", form + "Gen.11.24", `line 2: not a relation: "Nahor@Gen.11.22-Luk(x)"`},
		"mother with no ID":   {"Nahor@Gen.11.22-Luk + Milcah", form + "Gen.11.24", `line 2: not a relation: "Milcah"`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadTIPNR(strings.NewReader("$========== PERSON(s)\n" +
				"Terah@Gen.11.24-Luk=H8646\tMan\t" + tc.parents + "\t\t\t\t>\n" + tc.form + "\n"))

			assert.ErrorContains(t, err, "tipnr.txt "+tc.want)
		})
	}
}

func TestFormNames(t *testing.T) {
	for translated, want := range map[string][]string{
		"Abram":                               {"Abram"},
		"Haran =ESV,KJV; Harran =NIV":         {"Haran", "Harran"},
		"Didymus =NIV,KJV; Twin =ESV":         {"Twin", "Didymus"},
		"Jether; Jethro =ESV,NIV,KJV":         {"Jethro", "Jether"},
		"Hoshea =ESV; Oshea =KJV;Hoshea =NIV": {"Hoshea", "Oshea"},
		"Achaicus =KJV; [ ] =ESV,NIV":         {"Achaicus"}, // the ESV leaves the name out
		"Jeuel =LK":                           {"Jeuel"},
	} {
		name, others := formNames(translated)

		assert.Equal(t, want, append([]string{name}, others...), translated)
	}
}

// a place that is also a person has parents, but its other fields are a
// place's, not relations.
func TestReadTIPNR_PlaceAndPerson(t *testing.T) {
	record := "$========== PLACE+PERSON\n" +
		"Eshtemoa@Jos.15.50-1Ch=H0851\tEshtemoa\tIshbah@1Ch.4.17 + \t\t" +
		"https://www.google.com/maps/@31.37,35.07,14z\thttps://palopenmaps.org/view/9999/@31.37,35.07\n"

	entities, err := ReadTIPNR(strings.NewReader(record))
	require.NoError(t, err)
	require.Len(t, entities, 1)

	assert.Equal(t, "place+person", entities[0].Kind)
	assert.Equal(t, []Relation{{ID: "Ishbah@1Ch.4.17"}}, entities[0].Fathers)
	assert.Empty(t, entities[0].Partners)
	assert.Empty(t, entities[0].Offspring)
}

func TestReadTheographic(t *testing.T) {
	people, err := ReadTheographicPeople(openTestdata(t, "theographic-people.json"))
	require.NoError(t, err)
	require.Len(t, people, 1)
	assert.Equal(t, "abraham_58", people[0].Lookup)
	assert.Equal(t, "Abraham", people[0].Name)
	assert.Equal(t, "Male", people[0].Gender)
	assert.NotEmpty(t, people[0].ID)
	assert.NotEmpty(t, people[0].Father)
	assert.NotEmpty(t, people[0].Partners)
	assert.Equal(t, "Abram", people[0].AlsoCalled)
	assert.Len(t, people[0].BirthPlace, 1)
	assert.Len(t, people[0].Siblings, 2)

	places, err := ReadTheographicPlaces(openTestdata(t, "theographic-places.json"))
	require.NoError(t, err)
	require.Len(t, places, 1)
	assert.Equal(t, "haran_527", places[0].Lookup)
	assert.Equal(t, "a6d9af3", places[0].OpenBibleID())
	assert.Equal(t, "Haran", places[0].ESVName)
	assert.NotEmpty(t, places[0].Latitude)

	events, err := ReadTheographicEvents(openTestdata(t, "theographic-events.json"))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "Abraham enters Canaan", events[0].Title)
	assert.Equal(t, "-1920", events[0].StartDate)
	assert.Len(t, events[0].Verses, 3)

	groups, err := ReadTheographicGroups(openTestdata(t, "theographic-people-groups.json"))
	require.NoError(t, err)
	require.Len(t, groups, 1)
	assert.Equal(t, "Tribe of Levi", groups[0].Name)
	assert.Len(t, groups[0].Members, 3)

	verses, err := ReadTheographicVerses(openTestdata(t, "theographic-verses.json"))
	require.NoError(t, err)
	require.Len(t, verses, 1)
	assert.Equal(t, "Gen.12.4", verses[0].OSIS)
	assert.Len(t, verses[0].People, 3)
	assert.Len(t, verses[0].Places, 1)
	assert.Contains(t, verses[0].People, people[0].ID, "Abraham is in Genesis 12:4")
	assert.Contains(t, verses[0].Places, places[0].ID, "Haran is in Genesis 12:4")
}

// the fields that fill the vault's properties are read: other names,
// birth and death, siblings and half-siblings, and what a place or group is
// part of.
func TestReadTheographic_PropertyFields(t *testing.T) {
	people, err := ReadTheographicPeople(strings.NewReader(`[{"id": "recA", "fields": {
		"name": "Jesus", "alsoCalled": "Christ", "surname": "Justus", "deathPlace": ["recP"],
		"halfSiblingsSameFather": ["recB"], "halfSiblingsSameMother": ["recC"]}}]`))
	require.NoError(t, err)
	require.Len(t, people, 1)
	assert.Equal(t, "Christ", people[0].AlsoCalled)
	assert.Equal(t, "Justus", people[0].Surname)
	assert.Equal(t, IDs{"recP"}, people[0].DeathPlace)
	assert.Equal(t, IDs{"recB"}, people[0].HalfSiblingsSameFather)
	assert.Equal(t, IDs{"recC"}, people[0].HalfSiblingsSameMother)

	places, err := ReadTheographicPlaces(strings.NewReader(`[{"id": "recP", "fields": {
		"displayTitle": "Akeldama", "aliases": "Field of Blood", "otherNames": ["recQ"], "partOf": ["recJ"]}}]`))
	require.NoError(t, err)
	require.Len(t, places, 1)
	assert.Equal(t, "Field of Blood", places[0].Aliases)
	assert.Equal(t, IDs{"recQ"}, places[0].OtherNames)
	assert.Equal(t, IDs{"recJ"}, places[0].PartOf)

	groups, err := ReadTheographicGroups(strings.NewReader(`[{"id": "recG", "fields": {
		"groupName": "Kohathites", "partOf": ["recL"]}}]`))
	require.NoError(t, err)
	require.Len(t, groups, 1)
	assert.Equal(t, IDs{"recL"}, groups[0].PartOf)
}

func TestReadTheographic_NotJSON(t *testing.T) {
	_, err := ReadTheographicPeople(strings.NewReader("<html>"))

	assert.ErrorContains(t, err, "theographic people")
}

func TestReadCrossReferencesZip(t *testing.T) {
	data, err := fs.ReadFile(os.DirFS("testdata"), "cross-references.zip")
	require.NoError(t, err)

	refs, err := ReadCrossReferencesZip(data)
	require.NoError(t, err)

	gen121 := Ref{Book: "Gen", Chapter: 12, Verse: 1}
	assert.Equal(t, []CrossReference{
		{From: gen121, To: Ref{"Gen", 15, 7}, ToEnd: Ref{"Gen", 15, 7}, Votes: 14},
		{From: gen121, To: Ref{"Ps", 45, 10}, ToEnd: Ref{"Ps", 45, 11}, Votes: 8},
		{From: Ref{"Gen", 1, 1}, To: Ref{"Exod", 31, 18}, ToEnd: Ref{"Exod", 31, 18}, Votes: -41},
	}, refs)
}

func TestReadCrossReferences_Errors(t *testing.T) {
	_, err := ReadCrossReferencesZip([]byte("not a zip"))
	require.Error(t, err)

	_, err = ReadCrossReferences(strings.NewReader("header\nGen.1.1\tGen.1.2\tmany\n"))
	assert.ErrorContains(t, err, "line 2")
}

func TestReadGeocoding(t *testing.T) {
	ancient, err := ReadAncientPlaces(openTestdata(t, "geocoding-ancient.jsonl"))
	require.NoError(t, err)
	require.Len(t, ancient, 1)

	haran := ancient[0]
	assert.Equal(t, "Haran", haran.Name)
	assert.Equal(t, []string{"settlement"}, haran.Types)
	assert.Equal(t, []string{"Gen.11.31", "Gen.11.32", "Gen.12.4", "Gen.12.5"}, haran.Verses)
	require.NotEmpty(t, haran.Identifications)
	assert.Equal(t, Identification{
		ID: "mc9a69d", Source: "modern", Score: 922, LonLat: "39.032778,36.864444",
	}, haran.Identifications[0])
	assert.Equal(t, []string{"Haran@Gen.11.31"}, haran.TIPNR)
	assert.Equal(t, []string{"Q199547"}, haran.Wikidata)

	modern, err := ReadModernPlaces(openTestdata(t, "geocoding-modern.jsonl"))
	require.NoError(t, err)
	require.Len(t, modern, 1)
	assert.Equal(t, "mc9a69d", modern[0].ID)
	assert.Equal(t, "Harran", modern[0].Name)
	assert.NotEmpty(t, modern[0].LonLat)
}

// a linked source can give several IDs, and an ancient place none.
func TestReadGeocoding_LinkedData(t *testing.T) {
	ancient, err := ReadAncientPlaces(strings.NewReader(
		`{"id": "a1", "linked_data": {"s3b25cf": {"ids": ["Bethel@Gen.12.8", "Bethel@Jos.12.16"]}}}` + "\n" +
			`{"id": "a2"}` + "\n"))
	require.NoError(t, err)
	require.Len(t, ancient, 2)

	assert.Equal(t, []string{"Bethel@Gen.12.8", "Bethel@Jos.12.16"}, ancient[0].TIPNR)
	assert.Empty(t, ancient[0].Wikidata)
	assert.Empty(t, ancient[1].TIPNR)
}

// a Theographic place's OpenBible.info ID is the end of its openBibleUri.
func TestTheographicPlace_OpenBibleID(t *testing.T) {
	assert.Empty(t, TheographicPlace{}.OpenBibleID())
	assert.Equal(t, "aea17b7", TheographicPlace{OpenBibleURI: "https://www.openbible.info/geo/ancient/aea17b7"}.OpenBibleID())
}

func TestReadGeocoding_BadLine(t *testing.T) {
	_, err := ReadModernPlaces(strings.NewReader("{\"id\": \"m1\"}\n\nnot json\n"))

	assert.ErrorContains(t, err, "modern.jsonl line 3")
}

// Load reads every source file, and says to fetch them when one is missing.
func TestLoad(t *testing.T) {
	lib, err := Load(os.DirFS("testdata"), nil)
	require.NoError(t, err)

	assert.Len(t, lib.Verses, 7)
	assert.Len(t, lib.TIPNR, 2)
	assert.Len(t, lib.TheographicPeople, 1)
	assert.Len(t, lib.TheographicGroups, 1)
	assert.Len(t, lib.TheographicPlaces, 1)
	assert.Len(t, lib.TheographicEvents, 1)
	assert.Len(t, lib.TheographicVerses, 1)
	assert.Len(t, lib.CrossReferences, 3)
	assert.Len(t, lib.AncientPlaces, 1)
	assert.Len(t, lib.ModernPlaces, 1)

	_, err = Load(os.DirFS(t.TempDir()), nil)
	require.ErrorContains(t, err, "bsb.txt")
	assert.ErrorContains(t, err, "run just fetch")
}
