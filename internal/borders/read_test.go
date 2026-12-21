package borders

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/write"
)

// genesis10 decides Canaan and the places of Genesis 10:19.
const genesis10 = `places:
  Canaan:
    tipnr_id: Canaan@Gen.9.18-Act
  Sidon:
    tipnr_id: Sidon@Gen.10.15-Act
  Gerar:
    tipnr_id: Gerar@Gen.10.19-2Ch
  Gaza:
    tipnr_id: Gaza@Gen.10.19-Act
  Haran (city):
    tipnr_id: Haran@Gen.11.31-Act
people:
  Heth:
    tipnr_id: Heth@Gen.10.15-1Ch
`

// readBorders reads genesis-10's borders file over the decisions above.
func readBorders(t *testing.T, chapter, borders string) ([]Border, []string, error) {
	t.Helper()

	decisions, err := write.ReadDecisions(fstest.MapFS{"genesis-10.yaml": {Data: []byte(genesis10)}})
	require.NoError(t, err)

	fsys := fstest.MapFS{}
	if borders != "" {
		fsys["genesis-10.yaml"] = &fstest.MapFile{Data: []byte(borders)}
	}

	return Read(fsys, chapter, decisions)
}

// a valid file's names resolve to note names, in the file's order.
func TestRead_Valid(t *testing.T) {
	borders, problems, err := readBorders(t, "genesis-10", `Canaan:
  - verses: [19]
    border_places: [Sidon, Gerar, Gaza]
  - verses: [20]
    border_places: [Gaza, Haran (city), Sidon]
`)
	require.NoError(t, err)
	assert.Empty(t, problems)
	assert.Equal(t, []Border{
		{Region: "canaan", RegionName: "Canaan", Verses: []int{19}, Places: []string{"sidon", "gerar", "gaza"}},
		{Region: "canaan", RegionName: "Canaan", Verses: []int{20}, Places: []string{"gaza", "haran-city", "sidon"}},
	}, borders)
}

// a misshapen file gives its shape problems and no borders.
func TestRead_Misshapen(t *testing.T) {
	borders, problems, err := readBorders(t, "genesis-10", "Canaan:\n  - verses: [19]\n")
	require.NoError(t, err)
	assert.Nil(t, borders)
	assert.Equal(t, []string{`Canaan, description 1: missing "border_places"`}, problems)
}

// a name no decisions file gives as a place, and too few places, are problems.
func TestRead_Unresolved(t *testing.T) {
	borders, problems, err := readBorders(t, "genesis-10", `Lebanon:
  - verses: [19]
    border_places: [Sidon, Lasha, Heth]
Canaan:
  - verses: [19]
    border_places: [Sidon, Gaza]
`)
	require.NoError(t, err)
	assert.Nil(t, borders)
	assert.Equal(t, []string{
		`Lebanon: no decisions file decides a place of that name`,
		`Lebanon, description 1: no decisions file decides a place named "Lasha"`,
		`Lebanon, description 1: no decisions file decides a place named "Heth"`,
		`Canaan, description 1: names 2 places: an outline needs at least 3`,
	}, problems)
}

// a chapter not imported, a malformed chapter or a missing borders file
// cannot be read.
func TestRead_Errors(t *testing.T) {
	valid := "Canaan:\n  - verses: [19]\n    border_places: [Sidon, Gerar, Gaza]\n"

	_, _, err := readBorders(t, "genesis-12", valid)
	require.ErrorIs(t, err, errChapter)
	require.ErrorContains(t, err, "genesis-12 has no decisions file: import it first")

	_, _, err = readBorders(t, "Genesis 10", valid)
	require.ErrorIs(t, err, errChapter)

	_, _, err = readBorders(t, "genesis-10", "")
	require.ErrorIs(t, err, errBorders)
}
