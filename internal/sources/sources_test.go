package sources

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/source"
)

const tipnrAbib = "\n$========== OTHER\nAbib@Exo.13.4-Est=H0024G\tA month\t\t\t\t\t>\t#Name of a month\tTime\n"

func TestLoad(t *testing.T) {
	all, err := Load(folder(t))
	require.NoError(t, err)

	genesis12, err := bible.ParseChapter("genesis-12")
	require.NoError(t, err)

	assert.Equal(t, &Sources{
		BibleText: []source.Verse{
			{Chapter: genesis12, Number: "1", Text: "Then the LORD said"},
			{Chapter: genesis12, Number: "2", Text: "I will make you"},
		},
		TheographicPeople: map[string]source.TheographicPerson{
			"rec1": {ID: "rec1", Fields: source.TheographicPersonFields{Name: "Abraham"}},
			"rec2": {ID: "rec2", Fields: source.TheographicPersonFields{Name: "Sarah"}},
		},
		TheographicPlaces: map[string]source.TheographicPlace{"rec3": {ID: "rec3"}},
		TheographicGroups: map[string]source.TheographicGroup{"rec4": {ID: "rec4"}},
		TheographicEvents: map[string]source.TheographicEvent{"rec5": {ID: "rec5"}},
		TheographicVerses: map[string]source.TheographicVerse{"rec6": {ID: "rec6"}},
		TIPNR: map[string]source.TIPNREntry{
			"Abib@Exo.13.4-Est": {ID: "Abib@Exo.13.4-Est", Kind: "OTHER", Description: "A month", Summary: "Name of a month"},
		},
		AncientPlaces: map[string]source.AncientPlace{"a1": {ID: "a1"}},
		ModernPlaces:  map[string]source.ModernPlace{"m1": {ID: "m1"}},
		CrossReferences: map[string][]source.CrossReference{
			"Gen.12.1": {
				{From: "Gen.12.1", ToFirst: "Gen.15.7", ToLast: "Gen.15.7", Votes: 14},
				{From: "Gen.12.1", ToFirst: "Acts.7.3", ToLast: "Acts.7.3", Votes: 20},
			},
			"Gen.12.2": {{From: "Gen.12.2", ToFirst: "Gen.17.6", ToLast: "Gen.17.6", Votes: 5}},
		},
	}, all)
}

func TestLoad_RefusesAMissingFile(t *testing.T) {
	files := folder(t)
	require.Len(t, files, 10)

	for name := range files {
		t.Run(name, func(t *testing.T) {
			files := folder(t)
			delete(files, name)

			_, err := Load(files)
			require.ErrorIs(t, err, fs.ErrNotExist)
			require.ErrorContains(t, err, name)
		})
	}
}

func TestLoad_RefusesABadFile(t *testing.T) {
	files := folder(t)
	files["theographic-people.json"].Data = []byte("Abraham")

	_, err := Load(files)
	require.ErrorContains(t, err, "theographic-people.json")
}

func TestLoad_RefusesAnIDUsedTwice(t *testing.T) {
	for name, test := range map[string]struct{ data, id string }{
		"theographic-people.json":        {`[{"id": "rec1"}, {"id": "rec1"}]`, "rec1"},
		"theographic-places.json":        {`[{"id": "rec3"}, {"id": "rec3"}]`, "rec3"},
		"theographic-people-groups.json": {`[{"id": "rec4"}, {"id": "rec4"}]`, "rec4"},
		"theographic-events.json":        {`[{"id": "rec5"}, {"id": "rec5"}]`, "rec5"},
		"theographic-verses.json":        {`[{"id": "rec6"}, {"id": "rec6"}]`, "rec6"},
		"tipnr.txt":                      {tipnrAbib + tipnrAbib, "Abib@Exo.13.4-Est"},
		"geocoding-ancient.jsonl":        {`{"id": "a1"}` + "\n" + `{"id": "a1"}`, "a1"},
		"geocoding-modern.jsonl":         {`{"id": "m1"}` + "\n" + `{"id": "m1"}`, "m1"},
	} {
		t.Run(name, func(t *testing.T) {
			files := folder(t)
			files[name].Data = []byte(test.data)

			_, err := Load(files)
			require.ErrorIs(t, err, errUsedID)
			require.ErrorContains(t, err, name)
			require.ErrorContains(t, err, test.id)
		})
	}
}

// folder returns the ten files, with an entry or two in each.
func folder(t *testing.T) fstest.MapFS {
	t.Helper()

	files := fstest.MapFS{}

	for name, data := range map[string]string{
		"bsb.txt": "Verse\tBerean Standard Bible\r\n" +
			"Genesis 12:1\tThen the LORD said\r\nGenesis 12:2\tI will make you\r\n",
		"theographic-people.json": `[{"id": "rec1", "fields": {"name": "Abraham"}},
			{"id": "rec2", "fields": {"name": "Sarah"}}]`,
		"theographic-places.json":        `[{"id": "rec3"}]`,
		"theographic-people-groups.json": `[{"id": "rec4"}]`,
		"theographic-events.json":        `[{"id": "rec5"}]`,
		"theographic-verses.json":        `[{"id": "rec6"}]`,
		"tipnr.txt":                      tipnrAbib,
		"geocoding-ancient.jsonl":        `{"id": "a1"}`,
		"geocoding-modern.jsonl":         `{"id": "m1"}`,
		"cross-references.zip": zipped(t, "From Verse\tTo Verse\tVotes\n"+
			"Gen.12.1\tGen.15.7\t14\nGen.12.2\tGen.17.6\t5\nGen.12.1\tActs.7.3\t20\n"),
	} {
		files[name] = &fstest.MapFile{Data: []byte(data)}
	}

	return files
}

// zipped returns the cross-references' archive.
func zipped(t *testing.T, text string) string {
	t.Helper()

	var archive bytes.Buffer

	writer := zip.NewWriter(&archive)

	file, err := writer.Create("cross_references.txt")
	require.NoError(t, err)

	_, err = file.Write([]byte(text))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return archive.String()
}
