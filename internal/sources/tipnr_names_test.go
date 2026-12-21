package sources

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnifiedName(t *testing.T) {
	assert.Equal(t, "Aphek", UnifiedName("Aphek@Jos.12.18-1Sa"))
	assert.Equal(t, "Abraham", UnifiedName("Abram|Abraham@Gen.11.26-1Pe"))
	assert.Equal(t, "Tribe of Levi", UnifiedName("Tribe of Levi"))
}

func TestTIPNRNames(t *testing.T) {
	names := IndexTIPNRNames([]TIPNREntity{
		{ID: "Aphek@Jos.13.4-Jdg", Kind: "place"},
		{ID: "Aphek@Jos.12.18-1Sa", Kind: "place"},
		{ID: "Aphek@1Ki.20.26-2Ki", Kind: "place"},
		{ID: "Canaan@Gen.9.18-1Ch", Kind: "person"},
		{ID: "Canaan@Gen.10.18-Act", Kind: "place"},
		{ID: "Abram|Abraham@Gen.11.26-1Pe", Kind: "person"},
	})

	ids := func(entities []TIPNREntity) []string {
		out := make([]string, 0, len(entities))
		for _, e := range entities {
			out = append(out, e.ID)
		}

		return out
	}

	assert.Equal(t, []string{"Aphek@Jos.13.4-Jdg", "Aphek@1Ki.20.26-2Ki"},
		ids(names.Others("Aphek", "Aphek@Jos.12.18-1Sa")), "three Apheks: the other two")
	assert.Len(t, names.Others("Aphek", ""), 3)
	assert.Equal(t, []string{"Canaan@Gen.10.18-Act"},
		ids(names.Others("Canaan", "Canaan@Gen.9.18-1Ch")), "a person and a place share a name")
	assert.Empty(t, names.Others("Abraham", "Abram|Abraham@Gen.11.26-1Pe"), "one entity, under its unified name")
	assert.Empty(t, names.Others("Isaac", ""))
}

// a linked name matches TIPNR's unique name equal to it, or else the one that
// is equal without its ending.
func TestTIPNRIDs_Match(t *testing.T) {
	ids := IndexTIPNRIDs([]TIPNREntity{
		{ID: "Haran@Gen.11.31-Act"},
		{ID: "Babylon@Gen.10.10"},
		{ID: "Abram|Abraham@Gen.11.26-1Pe"},
		{ID: "Gog@Ezk.38.2-Rev"},
		{ID: "Gog@Ezk.38.2-"},
	})

	for linked, want := range map[string]string{
		"Haran@Gen.11.31-Act": "Haran@Gen.11.31-Act",
		"Haran@Gen.11.31":     "Haran@Gen.11.31-Act",
		"Babylon@Gen.10.10":   "Babylon@Gen.10.10",
		"Abraham@Gen.11.26":   "Abram|Abraham@Gen.11.26-1Pe",
		"Gog@Ezk.38.2":        "",
		"Shinar@Gen.10.10":    "",
	} {
		got, ok := ids.Match(linked)
		assert.Equal(t, want, got, linked)
		assert.Equal(t, want != "", ok, linked)
	}
}
