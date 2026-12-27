package legacywrite

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/legacybrief"
	"github.com/zerdaks/open-book/internal/library"
	"github.com/zerdaks/open-book/internal/vault"
)

// loadLibrary loads the source excerpts, whose only records are Abraham's, Haran
// the city's and Abraham's entry into Canaan, and adds short records for the
// people and verses those refer to.
func loadLibrary(t *testing.T) *library.Library {
	t.Helper()

	lib, err := library.Load(os.DirFS("../library/testdata"), nil)
	require.NoError(t, err)

	lib.TheographicPeople = append(
		lib.TheographicPeople,
		library.TheographicPerson{ID: "recXBYSWubfkpqNQm", Lookup: "terah_2841", Name: "Terah"},
		library.TheographicPerson{ID: "rechda7WMDuW1jBTq", Lookup: "sarah_2473", Name: "Sarah", AlsoCalled: "Sarai"},
		library.TheographicPerson{ID: "recH5aFqTzpwfDSRi", Lookup: "lot_1830", Name: "Lot"},
	)
	lib.TIPNR = append(
		lib.TIPNR,
		library.TIPNREntity{ID: "Terah@Gen.11.24-Luk", Kind: "person"},
		library.TIPNREntity{ID: "Sarah@Gen.11.29-1Pe", Kind: "person"},
	)
	lib.TheographicVerses = append(
		lib.TheographicVerses,
		library.TheographicVerse{ID: "recVgar4gTGR2K8Qh", OSIS: "Gen.12.1"},
		library.TheographicVerse{ID: "recSaKMEcqIIbKjhk", OSIS: "Gen.12.2"},
		library.TheographicVerse{ID: "recR3xG3sc4IibfJv", OSIS: "Gen.12.3"},
	)

	return lib
}

// genesis12 decides everything the sources say about Genesis 12:1–5.
const genesis12 = `
people:
  Abraham:
    theographic_id: reccdFYIq50NyxNej
    tipnr_id: Abraham@Gen.11.26-1Pe
    wikidata: Q9181
  Sarah: {theographic_id: rechda7WMDuW1jBTq, tipnr_id: Sarah@Gen.11.29-1Pe}
  Terah: {theographic_id: recXBYSWubfkpqNQm, tipnr_id: Terah@Gen.11.24-Luk}
  Lot: {theographic_id: recH5aFqTzpwfDSRi}
places:
  Haran (city):
    theographic_id: recyuzIRhPm1IFEu0
    tipnr_id: Haran@Gen.11.31-Act
    openbible: a6d9af3
    certainty: probable
events:
  Abraham enters Canaan: {theographic_id: rechJv1ksZ00ye38i}
links:
  1:
    - Abram: Abraham
  4:
    - Abram: Abraham
    - Lot: Lot
    - Abram: Abraham
    - Haran: Haran (city)
  5:
    - Abram: Abraham
    - Sarai: Sarah
    - Lot: Lot
    - Haran: Haran (city)
skip:
  reccZB8SVU5bEMcgo: everywhere # God
  Early Patriarch: everywhere
  # Named in no chapter imported here.
  recL1zd3NT68owBAG: everywhere
  recr0xWgepJBPsiGH: everywhere
  Hagar@Gen.16.1-Gal: everywhere
  Keturah@Gen.25.1-1Ch: everywhere
  recAZ1svRqs8DDACR: everywhere
  reco9eltuMG5wxarS: everywhere
  Nahor@Gen.11.26-: everywhere
  Haran@Gen.11.26-: everywhere
  recgQtoCtBjbsPwAw: everywhere
  rechHR2dYztVvgNWa: everywhere
  recRxBBePxyyV6TFO: everywhere
  recUySlrBva4ffoVs: everywhere
  recXveJRjCtPNMLqs: everywhere
  recc78JIsfuTy7cNu: everywhere
`

func decide(t *testing.T, files map[string]string) (*Decisions, error) {
	t.Helper()

	fsys := fstest.MapFS{}
	for name, contents := range files {
		fsys[name+".yaml"] = &fstest.MapFile{Data: []byte(contents)}
	}

	return ReadDecisions(fsys)
}

// chapter writes a chapter over a vault, given as paths and contents.
func chapter(t *testing.T, lib *library.Library, slug string, files, vaultFiles map[string]string) (Result, error) {
	t.Helper()

	decisions, err := decide(t, files)
	if err != nil {
		return Result{}, err
	}

	book, number, err := legacybrief.ParseChapter(slug)
	require.NoError(t, err)

	b, err := legacybrief.Gather(lib, book, number)
	require.NoError(t, err)

	return Chapter(lib, b, decisions, read(t, vaultFiles))
}

func read(t *testing.T, vaultFiles map[string]string) []vault.Note {
	t.Helper()

	fsys := fstest.MapFS{}
	for path, contents := range vaultFiles {
		fsys[path] = &fstest.MapFile{Data: []byte(contents)}
	}

	notes, err := vault.ReadVault(fsys)
	require.NoError(t, err)

	return notes
}

func contents(r Result) map[string]string {
	files := map[string]string{}
	for _, f := range r.Files {
		files[f.Path] = f.Contents
	}

	return files
}

func writeGenesis12(t *testing.T, decisions string, vaultFiles map[string]string) Result {
	t.Helper()

	r, err := chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-12": decisions}, vaultFiles)
	require.NoError(t, err)

	return r
}

// with returns genesis12 with one part replaced.
func with(t *testing.T, old, replacement string) string {
	t.Helper()
	require.Contains(t, genesis12, old)

	return strings.Replace(genesis12, old, replacement, 1)
}

func TestChapter(t *testing.T) {
	r := writeGenesis12(t, genesis12, nil)
	files := contents(r)

	assert.Empty(t, r.Undecided)
	assert.Empty(t, vault.Check(read(t, files)))

	assert.Equal(t, `---
aliases:
  - Abraham
  - Abram
instance_of: person
father: "[[terah]]"
spouse:
  - "[[sarah]]"
sibling:
  - "[[sarah]]"
date_of_birth: -1996
date_of_death: -1821
verse_count: 3
chronology: traditional
sources:
  - Theographic Bible Metadata
  - TIPNR
  - Wikidata
wikidata: Q9181
theographic_id:
  - reccdFYIq50NyxNej
tipnr_id: Abraham@Gen.11.26-1Pe
---
`, files["people/abraham.md"])

	assert.Equal(t, `---
aliases:
  - Haran (city)
  - Haran
  - Harran
  - Charran
instance_of: place
place_type:
  - settlement
coordinate_location: [36.864444, 39.032778]
coordinate_confidence: 922
verse_count: 3
sources:
  - Theographic Bible Metadata
  - OpenBible.info Bible Geocoding
  - TIPNR
  - Wikidata
certainty: probable
wikidata: Q199547
theographic_id:
  - recyuzIRhPm1IFEu0
tipnr_id: Haran@Gen.11.31-Act
---
`, files["places/haran-city.md"])

	assert.Equal(t, `---
aliases:
  - Abraham enters Canaan
instance_of: event
participant:
  - "[[abraham]]"
  - "[[lot]]"
  - "[[sarah]]"
location:
  - "[[haran-city]]"
verses:
  - "[[genesis-12#^v1|Genesis 12:1–3]]"
point_in_time: -1921
chronology: traditional
sources:
  - Theographic Bible Metadata
theographic_id:
  - rechJv1ksZ00ye38i
---
`, files["events/abraham-enters-canaan.md"])

	assert.NotContains(t, files, "people/terah.md", "a verse does not name him, so only links do")

	note := files["bible/genesis/genesis-12.md"]
	assert.True(t, strings.HasPrefix(note, "---\naliases:\n  - Genesis 12\n---\n\n1 Then the LORD said to [[abraham|Abram]], “Leave"))
	assert.Contains(t, note, "\n\n4 So [[abraham|Abram]] departed, as the LORD had directed him, and [[lot|Lot]] went "+
		"with him. [[abraham|Abram]] was seventy-five years old when he left [[haran-city|Haran]]. ^v4\n\n")
	assert.True(t, strings.HasSuffix(note, " ^v5\n\n## Cross-references\n\n"+
		"- Verse 1: [[genesis-15#^v7|Genesis 15:7]] (14), [[psalm-45#^v10|Psalm 45:10–11]] (8)\n"))
}

var linkMarkup = regexp.MustCompile(`\[\[[^|\]]*\|([^\]]*)\]\]`)

// the verse text is the Berean Standard Bible's, word for word.
func TestChapter_VerseText(t *testing.T) {
	lib := loadLibrary(t)
	notes := read(t, contents(writeGenesis12(t, genesis12, nil)))

	for _, n := range notes {
		if !n.IsChapter() {
			continue
		}

		require.Len(t, n.Verses, 5)

		for i, v := range n.Verses {
			assert.Equal(t, lib.Verses[i].Text, linkMarkup.ReplaceAllString(v.Text, "$1"))
		}
	}
}

// a second run changes nothing, and a note keeps the body written by hand.
func TestChapter_SecondRun(t *testing.T) {
	files := contents(writeGenesis12(t, genesis12, nil))
	files["people/abraham.md"] += "\nProse with a [[sarah|link]].\n"

	r := writeGenesis12(t, genesis12, files)

	assert.Equal(t, files, contents(r))
}

// what no decision covers is listed, and left out of the notes.
func TestChapter_Undecided(t *testing.T) {
	r := writeGenesis12(t, `
people:
  Abraham: {theographic_id: reccdFYIq50NyxNej, tipnr_id: Abraham@Gen.11.26-1Pe}
  Terah: {theographic_id: recXBYSWubfkpqNQm}
links:
  4: [Abram: Abraham]
skip:
  recH5aFqTzpwfDSRi: [4]
`, nil)

	for _, want := range []string{
		`verse 1: TIPNR records "Abram", Abraham@Gen.11.26-1Pe`,
		`verse 4: another "Abram" is not decided: link it, or give it ~`,
		`verse 4: TIPNR records "Haran", Haran@Gen.11.31-Act`,
		"verse 4: Theographic Bible Metadata records haran_527 (recyuzIRhPm1IFEu0)",
		"verse 4: OpenBible.info Bible Geocoding records Haran (a6d9af3)",
		"verse 4: Theographic Bible Metadata records the event Abraham enters Canaan (rechJv1ksZ00ye38i)",
		"Abraham: father: TIPNR gives Terah@Gen.11.24-Luk, which no decision names",
		"Abraham: spouse: TIPNR gives Sarah@Gen.11.29-1Pe, which no decision names",
		"Abraham: member_of: TIPNR gives Early Patriarch, which no decision names",
	} {
		assert.Contains(t, r.Undecided, want)
	}

	for _, u := range r.Undecided {
		assert.NotContains(t, u, "verse 4: Theographic Bible Metadata records lot_1830")
	}

	abraham := contents(r)["people/abraham.md"]
	assert.NotContains(t, abraham, "father", "TIPNR's father is not decided, so the sources may disagree")
	assert.NotContains(t, abraham, "spouse")
}

// a word given ~ stays plain text, and the next use of it can be linked.
func TestChapter_PlainWord(t *testing.T) {
	r := writeGenesis12(t, with(t, "  4:\n    - Abram: Abraham\n", "  4:\n    - Abram: ~\n"), nil)

	assert.Empty(t, r.Undecided)
	assert.Contains(t, contents(r)["bible/genesis/genesis-12.md"], "4 So Abram departed")
	assert.Contains(t, contents(r)["bible/genesis/genesis-12.md"], "[[abraham|Abram]] was seventy-five")
}

// sources that disagree are listed until the decisions choose.
func TestChapter_Conflict(t *testing.T) {
	lib := loadLibrary(t)
	lib.TIPNR = append(lib.TIPNR, library.TIPNREntity{ID: "Nahor@Gen.11.22-Luk", Kind: "person"})

	for i := range lib.TIPNR {
		if lib.TIPNR[i].ID == "Abraham@Gen.11.26-1Pe" {
			lib.TIPNR[i].Fathers = []library.Relation{{ID: "Nahor@Gen.11.22-Luk"}}
		}
	}

	decisions := with(t, "people:\n", "people:\n  Nahor: {tipnr_id: Nahor@Gen.11.22-Luk}\n")

	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)
	assert.Equal(t, []string{"Abraham: father: the sources give Terah and Nahor: choose one"}, r.Undecided)
	assert.NotContains(t, contents(r)["people/abraham.md"], "father")

	for choice, want := range map[string]string{"[Nahor]": `father: "[[nahor]]"`, "[]": ""} {
		chosen := strings.Replace(decisions, "    wikidata: Q9181\n", "    wikidata: Q9181\n    choose: {father: "+choice+"}\n", 1)

		r, err = chapter(t, lib, "genesis-12", map[string]string{"genesis-12": chosen}, nil)
		require.NoError(t, err)
		assert.Empty(t, r.Undecided)

		if want == "" {
			assert.NotContains(t, contents(r)["people/abraham.md"], "father")
		} else {
			assert.Contains(t, contents(r)["people/abraham.md"], want)
		}
	}
}

// what the sources say of any of an entity's records reaches its one note,
// and records that disagree wait for a decision.
func TestChapter_SeveralRecords(t *testing.T) {
	lib := loadLibrary(t)
	lib.TheographicPlaces = append(lib.TheographicPlaces,
		library.TheographicPlace{ID: "recCharran", Lookup: "charran_1", KJVName: "Charran"})
	lib.TheographicPeople = append(lib.TheographicPeople,
		library.TheographicPerson{ID: "recAbram", Lookup: "abram_1", Name: "Abram", BirthYear: "-1990"})

	for i := range lib.TheographicEvents {
		if lib.TheographicEvents[i].ID == "rechJv1ksZ00ye38i" {
			lib.TheographicEvents[i].Locations = []string{"recCharran"}
		}
	}

	// The event's other locations are now named by no source, so not skipped.
	unskip := strings.NewReplacer("  recRxBBePxyyV6TFO: everywhere\n", "", "  recUySlrBva4ffoVs: everywhere\n", "")

	write := func(decisions string) Result {
		r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": unskip.Replace(decisions)}, nil)
		require.NoError(t, err)

		return r
	}

	r := write(genesis12)
	assert.Equal(t, []string{"Abraham enters Canaan: location: Theographic Bible Metadata gives " +
		"charran_1 (recCharran), which no decision names"}, r.Undecided)

	r = write(with(t, "recyuzIRhPm1IFEu0", "[recyuzIRhPm1IFEu0, recCharran]"))
	assert.Empty(t, r.Undecided)
	assert.Contains(t, contents(r)["events/abraham-enters-canaan.md"], "location:\n  - \"[[haran-city]]\"\n")
	assert.Contains(t, contents(r)["places/haran-city.md"], "  - Charran\n")
	assert.Contains(t, contents(r)["places/haran-city.md"], "theographic_id:\n  - recyuzIRhPm1IFEu0\n  - recCharran\n")
	assert.Empty(t, vault.Check(read(t, contents(r))))

	r = write(with(t, "reccdFYIq50NyxNej", "[reccdFYIq50NyxNej, recAbram]"))
	assert.Contains(t, r.Undecided,
		"Abraham: date_of_birth: its Theographic Bible Metadata records give different dates: choose []")
	assert.NotContains(t, contents(r)["people/abraham.md"], "date_of_birth")
	assert.Contains(t, contents(r)["people/abraham.md"], "father: \"[[terah]]\"")
}

// verse_count counts each verse once across an entity's Theographic records,
// and is left out when they name no verse.
func TestChapter_VerseCount(t *testing.T) {
	lib := loadLibrary(t)

	var shared string

	for _, p := range lib.TheographicPeople {
		if p.ID == "reccdFYIq50NyxNej" {
			require.Len(t, p.Verses, 3)
			shared = p.Verses[0]
		}
	}

	lib.TheographicPeople = append(lib.TheographicPeople, library.TheographicPerson{
		ID: "recAbram", Lookup: "abram_1", Name: "Abram", Verses: library.IDs{shared, "recOtherVerse"},
	})

	decisions := with(t, "reccdFYIq50NyxNej", "[reccdFYIq50NyxNej, recAbram]")
	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)

	files := contents(r)
	require.Contains(t, files, "people/sarah.md")
	assert.Contains(t, files["people/abraham.md"], "\nverse_count: 4\n", "the shared verse counts once")
	assert.NotContains(t, files["people/sarah.md"], "verse_count", "her record names no verse")
	assert.Empty(t, vault.Check(read(t, files)))
}

// a fact the decisions leave out is blank too.
func TestChapter_Blank(t *testing.T) {
	r := writeGenesis12(t, with(t, "    wikidata: Q9181\n", "    wikidata: Q9181\n    choose: {father: []}\n"), nil)

	assert.Equal(t, []string{
		"people: father: all 3",
		"people: mother: all 3",
		"people: spouse: Lot",
		"people: sibling: Lot",
		"people: date_of_birth: Lot, Sarah",
		"people: date_of_death: Lot, Sarah",
		"people: place_of_birth: all 3",
		"people: place_of_death: all 3",
		"people: member_of: all 3",
		"places: located_in: Haran (city)",
		"events: part_of: Abraham enters Canaan",
		"events: time_period: Abraham enters Canaan",
		"events: follows: Abraham enters Canaan",
	}, r.Blank)
	assert.Empty(t, r.Undecided)
}

// a relative only one source gives is written, and listed.
func TestChapter_OneSource(t *testing.T) {
	lib := loadLibrary(t)

	for i := range lib.TheographicPeople {
		if lib.TheographicPeople[i].ID == "reccdFYIq50NyxNej" {
			lib.TheographicPeople[i].Partners = nil
		}
	}

	// Abraham's other partners are now named by no source, so not skipped.
	decisions := strings.NewReplacer("  recL1zd3NT68owBAG: everywhere\n", "", "  recr0xWgepJBPsiGH: everywhere\n", "").
		Replace(genesis12)

	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)

	assert.Contains(t, r.OneSource, "TIPNR: Abraham: spouse: Sarah")
	assert.NotContains(t, strings.Join(r.OneSource, "\n"), "father", "both sources give Terah")
	assert.Contains(t, contents(r)["people/abraham.md"], "spouse:\n  - \"[[sarah]]\"\n")
}

// a choice about a spouse or sibling holds in both people's notes.
func TestChapter_ChoiceHoldsOnBothSides(t *testing.T) {
	r := writeGenesis12(t, with(t, "    wikidata: Q9181\n", "    wikidata: Q9181\n    choose: {sibling: []}\n"), nil)

	assert.Empty(t, r.Undecided)
	assert.NotContains(t, contents(r)["people/abraham.md"], "sibling")
	assert.NotContains(t, contents(r)["people/sarah.md"], "sibling")
	assert.Contains(t, contents(r)["people/sarah.md"], "spouse")
}

// a relation TIPNR marks as uncertain waits for a choice; one it marks as an
// ancestor is not a father.
func TestChapter_MarkedRelations(t *testing.T) {
	for marks, want := range map[string][]string{
		"?": {"Sarah: father: TIPNR is uncertain of Terah: choose it, or choose without it"},
		"a": nil,
	} {
		lib := loadLibrary(t)

		for i := range lib.TIPNR {
			if lib.TIPNR[i].ID == "Sarah@Gen.11.29-1Pe" {
				lib.TIPNR[i].Fathers = []library.Relation{{ID: "Terah@Gen.11.24-Luk", Marks: marks}}
			}
		}

		r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": genesis12}, nil)
		require.NoError(t, err)
		assert.Equal(t, want, r.Undecided)
		assert.NotContains(t, contents(r)["people/sarah.md"], "father")
	}
}

// several candidate sites wait for a decision.
func TestChapter_Sites(t *testing.T) {
	lib := loadLibrary(t)
	lib.AncientPlaces[0].Identifications = append(lib.AncientPlaces[0].Identifications,
		library.Identification{ID: "m000001", LonLat: "1.50,2.25"})

	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": genesis12}, nil)
	require.NoError(t, err)
	assert.Equal(t, []string{"Haran (city): coordinate_location: OpenBible.info Bible Geocoding proposes 2 sites: " +
		"name one as site, or choose []"}, r.Undecided)
	assert.NotContains(t, contents(r)["places/haran-city.md"], "coordinate")

	chosen := with(t, "    openbible: a6d9af3\n", "    openbible: a6d9af3\n    site: m000001\n")
	r, err = chapter(t, lib, "genesis-12", map[string]string{"genesis-12": chosen}, nil)
	require.NoError(t, err)
	assert.Empty(t, r.Undecided)
	assert.Contains(t, contents(r)["places/haran-city.md"], "coordinate_location: [2.25, 1.50]\n")
}

// an existing note found under another name is never renamed: write stops.
func TestChapter_NoRename(t *testing.T) {
	files := contents(writeGenesis12(t, genesis12, nil))
	files["people/abram.md"] = files["people/abraham.md"]
	delete(files, "people/abraham.md")

	_, err := chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-12": genesis12}, files)
	require.ErrorContains(t, err, `genesis-12: "Abraham"'s note is people/abram.md, but the decisions name it people/abraham.md`)
}

// another chapter's decisions apply too, and bring existing notes of people's
// spouses and siblings up to date, so both sides agree.
func TestChapter_OtherChapters(t *testing.T) {
	sarah := "---\naliases:\n  - Sarah\ninstance_of: person\nsources:\n  - TIPNR\ntipnr_id: Sarah@Gen.11.29-1Pe\n---\n"
	people := "  Sarah: {theographic_id: rechda7WMDuW1jBTq, tipnr_id: Sarah@Gen.11.29-1Pe}\n"
	decisions := strings.Replace(with(t, people, ""), "    - Sarai: Sarah\n", "", 1)

	r, err := chapter(t, loadLibrary(t), "genesis-12",
		map[string]string{"genesis-12": decisions, "genesis-11": "people:\n" + people},
		map[string]string{"people/sarah.md": sarah})
	require.NoError(t, err)

	assert.Contains(t, contents(r)["people/sarah.md"], "spouse:\n  - \"[[abraham]]\"\n")
	assert.Empty(t, vault.Check(read(t, contents(r))))
}

// an event in a period has a time_period; one in a larger event is part_of it.
// Both are written with the chapter, since they cover its verses too.
func TestChapter_LargerEventAndPeriod(t *testing.T) {
	lib := loadLibrary(t)
	lib.TheographicEvents = append(lib.TheographicEvents, library.TheographicEvent{
		ID: "recc78JIsfuTy7cNu", Title: "Sojourn in Canaan and Egypt", StartDate: "-1920", Duration: "430Y",
		Verses: library.IDs{"recVgar4gTGR2K8Qh"},
	})

	for section, want := range map[string]string{
		"events":  `part_of: "[[sojourn-in-canaan-and-egypt]]"`,
		"periods": `time_period: "[[sojourn-in-canaan-and-egypt]]"`,
	} {
		sojourn := "  Sojourn in Canaan and Egypt: {theographic_id: recc78JIsfuTy7cNu}\n"
		decisions := strings.Replace(genesis12, "  recc78JIsfuTy7cNu: everywhere\n", "", 1)

		if section == "events" {
			decisions = strings.Replace(decisions, "events:\n", "events:\n"+sojourn, 1)
		} else {
			decisions += "periods:\n" + sojourn
		}

		r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
		require.NoError(t, err)
		assert.Empty(t, r.Undecided)
		assert.Contains(t, contents(r)["events/abraham-enters-canaan.md"], want)

		larger := contents(r)[section+"/sojourn-in-canaan-and-egypt.md"]
		assert.Contains(t, larger, "start_time: -1921\nend_time: -1491\n")
		assert.Empty(t, vault.Check(read(t, contents(r))))
	}
}

// a period's participants are written as an event's: one a decision names is
// linked, and one none names is undecided.
func TestChapter_PeriodParticipants(t *testing.T) {
	lib := loadLibrary(t)
	lib.TheographicEvents = append(lib.TheographicEvents, library.TheographicEvent{
		ID: "recc78JIsfuTy7cNu", Title: "Sojourn in Canaan and Egypt", StartDate: "-1920", Duration: "430Y",
		Participants: library.IDs{"reccdFYIq50NyxNej", "recPharaoh"},
	})

	decisions := strings.Replace(genesis12, "  recc78JIsfuTy7cNu: everywhere\n", "", 1) +
		"periods:\n  Sojourn in Canaan and Egypt: {theographic_id: recc78JIsfuTy7cNu}\n"

	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)

	assert.Contains(t, contents(r)["periods/sojourn-in-canaan-and-egypt.md"], "participant:\n  - \"[[abraham]]\"\n")
	assert.Contains(t, strings.Join(r.Undecided, "\n"), "recPharaoh")
}

// a people TIPNR lists under its land has a note of its own, with the same ID.
func TestChapter_GroupListedUnderPlace(t *testing.T) {
	lib := loadLibrary(t)

	for i := range lib.TIPNR {
		if lib.TIPNR[i].ID == "Haran@Gen.11.31-Act" {
			lib.TIPNR[i].Forms = append(lib.TIPNR[i].Forms, library.TIPNRForm{Significance: "Group", Name: "Haranite"})
		}
	}

	decisions := genesis12 + "groups:\n  Haranite: {tipnr_id: Haran@Gen.11.31-Act}\n"
	decisions = strings.Replace(decisions, "    - Lot: Lot\n    - Haran: Haran (city)\n", "    - Haran: Haranite\n", 1)

	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)

	group := contents(r)["groups/haranite.md"]
	assert.Contains(t, group, "instance_of: group\nsources:\n  - TIPNR\ntipnr_id: Haran@Gen.11.31-Act\n---\n")
	assert.NotContains(t, contents(r)["places/haran-city.md"], "Haranite")
}

// a chapter that names nobody needs only an empty decisions file.
func TestChapter_EmptyDecisions(t *testing.T) {
	r, err := chapter(t, loadLibrary(t), "1-samuel-1", map[string]string{"1-samuel-1": ""}, nil)
	require.NoError(t, err)
	require.Len(t, r.Files, 1)
	assert.Equal(t, "bible/1-samuel/1-samuel-1.md", r.Files[0].Path)
	assert.NotContains(t, r.Files[0].Contents, "Cross-references")
}

// a decision that cannot be followed stops the chapter.
func TestChapter_Errors(t *testing.T) {
	for _, test := range []struct{ old, replacement, want string }{
		{"- Lot: Lot", "- Lott: Lot", `verse 4 has no "Lott" after`},
		{"- Lot: Lot", "- Lo: Lot", `verse 4 has no "Lo" after`},
		{"- Lot: Lot", "- Lot: Lott", `"Lot" links to "Lott", which no decision names`},
		{"  5:\n", "  6:\n", "has no verse 6"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {theographic_id: recNone}", "has no person recNone"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {theographic_id: [recH5aFqTzpwfDSRi, recNone]}", "has no person recNone"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {theographic_id: [recH5aFqTzpwfDSRi, reccdFYIq50NyxNej]}", "are the same entity"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {wikidata: Q1}", "no theographic_id or tipnr_id"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {theographic_id: reccdFYIq50NyxNej}", "are the same entity"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {site: m1, theographic_id: recH5aFqTzpwfDSRi}", `"Lot" cannot have site`},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {id: recH5aFqTzpwfDSRi}", `"Lot" cannot have id`},
		{"openbible: a6d9af3", "openbible: a6d9af3\n    site: m1", "has the site m1, which"},
		{"openbible: a6d9af3", "openbible: none", "has no place none"},
		{"openbible: a6d9af3", "site: m1", "has the site m1, which"},
		{"certainty: probable", "certainty: sure", `not "probable" or "possible"`},
		{"wikidata: Q9181", "wikidata: Abraham", "not an item ID"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {theographic_id: H5aFqTzpwfDSRi}", "not a Theographic record ID"},
		{"tipnr_id: Abraham@Gen.11.26-1Pe", "tipnr_id: Abraham@Gen", "not a TIPNR unique name"},
		{"tipnr_id: Abraham@Gen.11.26-1Pe", "tipnr_id: Abraham@Genesis 11", "not a TIPNR unique name"},
		{"wikidata: Q9181", "choose: {colour: []}", "chooses colour, which is not a choice for a person"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{theographic_id: rechJv1ksZ00ye38i, tipnr_id: Abraham@Gen.11.26-1Pe}", "cannot have tipnr_id"},
		{"wikidata: Q9181", "choose: {father: [Lot]}", `chooses "Lot" for father, which no source gives`},
		{"wikidata: Q9181", "choose: {date_of_birth: [Lot]}", "can only be left out"},
		{"wikidata: Q9181", "choose: {location: []}", "not a choice for a person"},
		{"reccZB8SVU5bEMcgo: everywhere", "reccZB8SVU5bEMcgo: always", `which is not "everywhere"`},
		{"reccZB8SVU5bEMcgo: everywhere", "recH5aFqTzpwfDSRi: everywhere", "also skipped everywhere"},
		{"reccZB8SVU5bEMcgo: everywhere", "recNone: everywhere", "genesis-12: skips recNone, which no source has"},
		{"reccZB8SVU5bEMcgo: everywhere", "recNone: [4]", "genesis-12: skips recNone, which no source has"},
		{"  Lot: {theographic_id: recH5aFqTzpwfDSRi}", "  Lot: {theographic_id: recH5aFqTzpwfDSRi, wikipedia: Lot}",
			`"Lot" cannot have wikipedia`},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{theographic_id: rechJv1ksZ00ye38i, verses: Gen.12.1}",
			"has verses but no wikipedia"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{theographic_id: rechJv1ksZ00ye38i, wikipedia: A, verses: Gen.12.1, wikidata: Q1}",
			"has wikipedia, so it cannot have theographic_id"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{wikipedia: Lech-Lecha, wikidata: Q1}", "has wikipedia but no verses"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{wikipedia: Lech-Lecha, verses: Gen.12.1-3}", "has wikipedia but no wikidata"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{wikipedia: Lech-Lecha, verses: Genesis 12:1, wikidata: Q1}",
			"not an OSIS verse or range"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{wikipedia: Lech-Lecha, verses: Gn.12.1, wikidata: Q1}", "unknown book"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{wikipedia: Lech-Lecha, verses: Gen.12.1-Exod.1.1, wikidata: Q1}",
			`has verses "Gen.12.1-Exod.1.1", which spans two books`},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{wikipedia: Lech-Lecha, verses: Gen.12.3-1, wikidata: Q1}", "runs backwards"},
		{"{theographic_id: rechJv1ksZ00ye38i}", "{wikipedia: Lech-Lecha, verses: [Gen.12.1-3, Gen.12.4-99], wikidata: Q1}",
			"the Berean Standard Bible has no verse Gen.12.99"},
	} {
		_, err := chapter(t, loadLibrary(t), "genesis-12",
			map[string]string{"genesis-12": with(t, test.old, test.replacement)}, nil)
		require.ErrorContains(t, err, test.want, test.replacement)
	}

	// The readable name must be one the sources use.
	renamed := strings.ReplaceAll(genesis12, ": Lot\n", ": Lothar\n")
	renamed = strings.Replace(renamed, "  Lot: {", "  Lothar: {", 1)
	renamed = strings.ReplaceAll(renamed, "- Lot: Lothar\n", "- his nephew: Lothar\n")
	_, err := decide(t, map[string]string{"genesis-12": renamed})
	require.NoError(t, err)

	lothar := strings.Replace(renamed, "    - his nephew: Lothar\n", "", 1)
	_, err = chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-12": lothar}, nil)
	assert.ErrorContains(t, err, `no source calls "Lothar" that: they have Lot`)
}

// a name TIPNR gives another entity anywhere in the Bible needs a qualifier,
// and one no other entity has does not.
func TestChapter_SharedName(t *testing.T) {
	lib := loadLibrary(t)
	lib.TIPNR = append(lib.TIPNR, library.TIPNREntity{ID: "Terah@Num.33.27-", Kind: "place"})

	_, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": genesis12}, nil)
	require.ErrorContains(t, err, `genesis-12: "Terah" needs a qualifier: TIPNR also gives the name to Terah@Num.33.27-`)

	qualified := with(t, "  Terah: {", "  Terah (son of Nahor): {")
	_, err = chapter(t, lib, "genesis-12", map[string]string{"genesis-12": qualified}, nil)
	require.NoError(t, err, "a qualified name")

	_, err = chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-12": genesis12}, nil)
	require.NoError(t, err, "a name no other entity has")
}

// an event Theographic lacks takes its verses from its verses: one verse, a
// range in a chapter, or a range over several chapters.
func TestReadDecisions_Passage(t *testing.T) {
	d, err := decide(t, map[string]string{"exodus-24": `
events:
  Mosaic covenant:
    wikipedia: Mosaic covenant
    verses: [Exod.19.1-24.11, Exod.34.27, Exod.34.10-Exod.34.12]
    wikidata: Q1
`})
	require.NoError(t, err)
	require.Len(t, d.entities, 1)

	ref := func(chapter, verse int) library.Ref { return library.Ref{Book: "Exod", Chapter: chapter, Verse: verse} }

	assert.Equal(t, []verseRange{
		{ref(19, 1), ref(24, 11)}, {ref(34, 27), ref(34, 27)}, {ref(34, 10), ref(34, 12)},
	}, d.entities[0].passage)

	_, err = chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-12": with(t,
		"{theographic_id: rechJv1ksZ00ye38i}", "{theographic_id: rechJv1ksZ00ye38i}\n  Lech-Lecha: "+
			"{wikipedia: Lech-Lecha, verses: Gen.12.1-3, wikidata: Q2}")}, nil)
	require.NoError(t, err, "an event Theographic lacks, beside one it has")
}

// an event Theographic lacks is written from its decisions by every chapter its
// passage touches, and comes out the same from each.
func TestChapter_EventFromWikipedia(t *testing.T) {
	lib := loadLibrary(t)
	for _, v := range []struct{ chapter, verse int }{{19, 1}, {19, 2}, {20, 1}, {24, 1}, {24, 2}, {25, 1}} {
		lib.Verses = append(lib.Verses, library.Verse{
			Ref: library.Ref{Book: "Exod", Chapter: v.chapter, Verse: v.verse}, Text: "And it came to pass.",
		})
	}

	files := map[string]string{
		"exodus-20": `
events:
  Mosaic covenant:
    wikipedia: Mosaic covenant
    verses: Exod.19.1-24.2
    wikidata: Q1
`,
		"exodus-24": "",
		"exodus-25": "",
	}

	written := map[string]string{}

	for _, slug := range []string{"exodus-20", "exodus-24", "exodus-25"} {
		r, err := chapter(t, lib, slug, files, nil)
		require.NoError(t, err, slug)
		assert.Empty(t, vault.Check(read(t, contents(r))), slug)
		written[slug] = contents(r)["events/mosaic-covenant.md"]
	}

	assert.Equal(t, `---
aliases:
  - Mosaic covenant
instance_of: event
verses:
  - "[[exodus-19#^v1|Exodus 19:1–2]]"
  - "[[exodus-20#^v1|Exodus 20:1]]"
  - "[[exodus-24#^v1|Exodus 24:1–2]]"
sources:
  - Wikipedia
  - Wikidata
wikidata: Q1
---
`, written["exodus-20"])
	assert.Equal(t, written["exodus-20"], written["exodus-24"], "the same note from either chapter")
	assert.Empty(t, written["exodus-25"], "a chapter the passage does not touch")
}

// one entity is decided once, and no two notes share a name.
func TestReadDecisions_Errors(t *testing.T) {
	lot := "people:\n  Lot: {theographic_id: recH5aFqTzpwfDSRi}\n"

	_, err := decide(t, map[string]string{"genesis-11": lot, "genesis-12": lot})
	require.ErrorContains(t, err, `"Lot" is already decided in genesis-11`)

	_, err = decide(t, map[string]string{"genesis-11": lot, "genesis-12": "places:\n  lot: {theographic_id: rec1}\n"})
	require.ErrorContains(t, err, `share the note name "lot"`)

	_, err = decide(t, map[string]string{"genesis-11": lot, "genesis-12": "places:\n  Lot (city): {theographic_id: rec1}\n"})
	require.ErrorContains(t, err, `"Lot" shares its name with "Lot (city)" (genesis-12): qualify both`)

	_, err = decide(t, map[string]string{"abraham": lot})
	require.ErrorContains(t, err, "not a chapter")

	_, err = chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-11": lot}, nil)
	require.ErrorContains(t, err, "genesis-12 has no decisions file")
}

// every spelling TIPNR gives a name is an alias, unless it is not a name.
func TestChapter_OtherSpellings(t *testing.T) {
	lib := loadLibrary(t)

	for i := range lib.TIPNR {
		if lib.TIPNR[i].ID == "Abraham@Gen.11.26-1Pe" {
			lib.TIPNR[i].Forms = append(lib.TIPNR[i].Forms,
				library.TIPNRForm{Significance: "Named", Name: "Abraham", OtherNames: []string{"Avraham", "his father"}})
		}
	}

	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": genesis12}, nil)
	require.NoError(t, err)

	assert.Contains(t, contents(r)["people/abraham.md"], "  - Avraham\n")
	assert.NotContains(t, contents(r)["people/abraham.md"], "his father")
}

// a place's IDs come from the links where its decision leaves them out.
func TestChapter_PlaceLinks(t *testing.T) {
	decisions := strings.Replace(genesis12, "    tipnr_id: Haran@Gen.11.31-Act\n    openbible: a6d9af3\n", "", 1)

	r, err := chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)
	assert.Empty(t, r.Undecided)
	assert.Empty(t, r.Linked)

	haran := contents(r)["places/haran-city.md"]
	assert.Contains(t, haran, "coordinate_location:")
	assert.Contains(t, haran, "wikidata: Q199547\n")
	assert.Contains(t, haran, "tipnr_id: Haran@Gen.11.31-Act\n")
}

// a decision that repeats or overrides a link is listed.
func TestChapter_PlaceLinksDecided(t *testing.T) {
	decisions := strings.Replace(genesis12, "    certainty: probable\n", "    certainty: probable\n    wikidata: Q3660711\n", 1)

	r, err := chapter(t, loadLibrary(t), "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)
	assert.Empty(t, r.Undecided)
	assert.Equal(t, []string{
		"Haran (city): openbible: a6d9af3 is linked already: remove it",
		"Haran (city): tipnr_id: Haran@Gen.11.31-Act is linked already: remove it",
		"Haran (city): wikidata: Q3660711 overrides the linked Q199547",
	}, r.Linked)
	assert.Contains(t, contents(r)["places/haran-city.md"], "wikidata: Q3660711\n")
}

// several linked values leave a place undecided; no link leaves it as decided.
func TestChapter_PlaceLinksSeveralOrNone(t *testing.T) {
	decisions := strings.Replace(genesis12, "    tipnr_id: Haran@Gen.11.31-Act\n    openbible: a6d9af3\n", "", 1)

	lib := loadLibrary(t)
	lib.TheographicPlaces[0].OpenBibleURI = ""

	r, err := chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)
	assert.Empty(t, r.Linked)
	assert.NotContains(t, contents(r)["places/haran-city.md"], "wikidata:")

	_, err = chapter(t, lib, "genesis-12", map[string]string{
		"genesis-12": strings.Replace(decisions, "    certainty: probable\n", "    site: mc9a69d\n", 1),
	}, nil)
	require.ErrorContains(t, err, "has a site but no openbible, given or linked")

	lib = loadLibrary(t)
	lib.TheographicPlaces = append(lib.TheographicPlaces, library.TheographicPlace{
		ID: "recHarran", OpenBibleURI: "https://www.openbible.info/geo/ancient/a6d9af4",
	})
	lib.AncientPlaces = append(lib.AncientPlaces, library.AncientPlace{ID: "a6d9af4", Name: "Harran"})
	decisions = strings.Replace(decisions, "theographic_id: recyuzIRhPm1IFEu0", "theographic_id: [recyuzIRhPm1IFEu0, recHarran]", 1)

	r, err = chapter(t, lib, "genesis-12", map[string]string{"genesis-12": decisions}, nil)
	require.NoError(t, err)
	assert.Contains(t, r.Undecided, "Haran (city): openbible: the links give a6d9af3 and a6d9af4: choose one")
}
