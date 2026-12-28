package decision

import (
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Empty(t *testing.T) {
	for _, data := range []string{"", "# names nobody\n"} {
		decision, err := Load(readSchema(t), []byte(data))
		require.NoError(t, err)
		assert.Equal(t, &Decision{}, decision)
	}
}

func TestLoad_Refuses(t *testing.T) {
	tests := map[string]struct{ data, want string }{
		"an unknown field":     {"people: {Lot: {tipnr_id: Lot@Gen.11.27-2Pe, nickname: L}}", "nickname"},
		"a wrong value":        {"people: {Lot: {tipnr_id: Lot@Gen.11.27-2Pe, wikidata: Lot}}", "/people/Lot/wikidata"},
		"an unknown certainty": {"people: {Lot: {tipnr_id: Lot@Gen.11.27-2Pe, certainty: sure}}", "/people/Lot/certainty"},
		"verse 0":              {"links: {0: [Abram: Abraham]}", "/links"},
		"an empty name":        {`links: {4: [Abram: ""]}`, "/links/4/0/Abram"},
		"links without verses": {"links: ~", "/links"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(readSchema(t), []byte(test.data))
			require.ErrorIs(t, err, errDecisions)
			require.ErrorContains(t, err, test.want)
		})
	}
}

// the rules on choices and lists.
func TestLoad_Rules(t *testing.T) {
	tests := map[string]struct{ data, want string }{
		"a person's choice":     {"people: {Lot: {theographic_id: rec1, choose: {fathr: []}}}", "'fathr' not allowed"},
		"a place's choice":      {"places: {Ur: {theographic_id: rec1, choose: {father: []}}}", "'father' not allowed"},
		"a group's choice":      {"groups: {Levites: {theographic_id: rec1, choose: {father: []}}}", "'father' not allowed"},
		"a name for a link":     {"groups: {Levites: {theographic_id: rec1, part_of: Nation of Israel}}", "/groups/Levites/part_of"},
		"an event's choice":     {"events: {Flood: {theographic_id: rec1, choose: {verses: []}}}", "'verses' not allowed"},
		"a period's choice":     {"periods: {Exile: {theographic_id: rec1, choose: {location: []}}}", "'location' not allowed"},
		"a choice repeated":     {"people: {Lot: {theographic_id: rec1, choose: {spouse: [Sarah, Sarah]}}}", "/people/Lot/choose/spouse"},
		"two fathers":           {"people: {Lot: {theographic_id: rec1, choose: {father: [Haran, Terah]}}}", "/people/Lot/choose/father"},
		"a date given":          {"people: {Lot: {theographic_id: rec1, choose: {date_of_birth: [Lot]}}}", "/people/Lot/choose/date_of_birth"},
		"an ID repeated":        {"people: {Lot: {theographic_id: [rec1, rec1]}}", "/people/Lot/theographic_id"},
		"a place repeated":      {"places: {Ur: {theographic_id: rec1, said_to_be_the_same_as: [\"[[babel]]\", \"[[babel]]\"]}}", "/places/Ur/said_to_be_the_same_as"},
		"a passage repeated":    {"events: {Flood: {wikipedia: Flood, wikidata: Q1, verses: [\"[[genesis-6#^v1]]\", \"[[genesis-6#^v1]]\"]}}", "/events/Flood/verses"},
		"verses not as links":   {"events: {Flood: {wikipedia: Flood, wikidata: Q1, verses: [Gen.6.1]}}", "/events/Flood/verses/0"},
		"a skipped verse twice": {"skip: {rec1: [2, 2]}", "/skip/rec1"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(readSchema(t), []byte(test.data))
			require.ErrorIs(t, err, errDecisions)
			require.ErrorContains(t, err, test.want)
		})
	}
}

func readSchema(t *testing.T) *Schema {
	t.Helper()

	schema, err := LoadSchema()
	require.NoError(t, err)

	return schema
}

func loadTestdata(t *testing.T, file string) *Decision {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS("testdata"), file)
	require.NoError(t, err)

	decision, err := Load(readSchema(t), data)
	require.NoError(t, err)

	return decision
}
