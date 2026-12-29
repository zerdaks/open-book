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

// the rules on leave_out and lists.
func TestLoad_Rules(t *testing.T) {
	tests := map[string]struct{ data, want string }{
		"a person's leave_out":   {"people: {Lot: {theographic_id: rec1, leave_out: [fathr]}}", "/people/Lot/leave_out/0"},
		"a place's leave_out":    {"places: {Ur: {theographic_id: rec1, leave_out: [father]}}", "/places/Ur/leave_out/0"},
		"a group's leave_out":    {"groups: {Levites: {theographic_id: rec1, leave_out: [father]}}", "/groups/Levites/leave_out/0"},
		"a place's father":       {"places: {Ur: {theographic_id: rec1, father: \"[[terah]]\"}}", "father"},
		"a group's father":       {"groups: {Levites: {theographic_id: rec1, father: \"[[levi]]\"}}", "father"},
		"a spouse repeated":      {"people: {Lot: {theographic_id: rec1, spouse: [\"[[sarah]]\", \"[[sarah]]\"]}}", "/people/Lot/spouse"},
		"a name for a link":      {"groups: {Levites: {theographic_id: rec1, part_of: Nation of Israel}}", "/groups/Levites/part_of"},
		"an event's leave_out":   {"events: {Flood: {theographic_id: rec1, leave_out: [verses]}}", "/events/Flood/leave_out/0"},
		"a period's leave_out":   {"periods: {Exile: {theographic_id: rec1, leave_out: [location]}}", "/periods/Exile/leave_out/0"},
		"a field left out twice": {"people: {Lot: {theographic_id: rec1, leave_out: [spouse, spouse]}}", "/people/Lot/leave_out"},
		"an empty leave_out":     {"people: {Lot: {theographic_id: rec1, leave_out: []}}", "/people/Lot/leave_out"},
		"an ID repeated":         {"people: {Lot: {theographic_id: [rec1, rec1]}}", "/people/Lot/theographic_id"},
		"a place repeated":       {"places: {Ur: {theographic_id: rec1, said_to_be_the_same_as: [\"[[babel]]\", \"[[babel]]\"]}}", "/places/Ur/said_to_be_the_same_as"},
		"an openbible, no site":  {"places: {Ur: {theographic_id: rec1, openbible: a6cf75c}}", "'site'"},
		"a site, no openbible":   {"places: {Ur: {theographic_id: rec1, site: aa01373}}", "'openbible'"},
		"a passage repeated":     {"events: {Flood: {wikipedia: Flood, wikidata: Q1, verses: [\"[[genesis-6#^v1]]\", \"[[genesis-6#^v1]]\"]}}", "/events/Flood/verses"},
		"verses not as links":    {"events: {Flood: {wikipedia: Flood, wikidata: Q1, verses: [Gen.6.1]}}", "/events/Flood/verses/0"},
		"a skipped verse twice":  {"skip: {rec1: [2, 2]}", "/skip/rec1"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(readSchema(t), []byte(test.data))
			require.ErrorIs(t, err, errDecisions)
			require.ErrorContains(t, err, test.want)
		})
	}
}

// God and the Holy Spirit have no notes.
func TestLoad_NoNotes(t *testing.T) {
	tests := map[string]struct{ data, want string }{
		"God in Theographic":             {"people: {God: {theographic_id: reccZB8SVU5bEMcgo}}", "/people/God/theographic_id"},
		"the Holy Spirit in Theographic": {"people: {Holy Spirit: {theographic_id: reco82mzy0XTzaOgv}}", "/people/Holy Spirit/theographic_id"},
		"God in a list":                  {"people: {God: {theographic_id: [rec1, reccZB8SVU5bEMcgo]}}", "/people/God/theographic_id/1"},
		"God in TIPNR":                   {"people: {God: {tipnr_id: LORD@Gen.1.1-Rev}}", "/people/God/tipnr_id"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(readSchema(t), []byte(test.data))
			require.ErrorIs(t, err, errDecisions)
			require.ErrorContains(t, err, test.want)
		})
	}
}

func TestLoad_SiteLeftOut(t *testing.T) {
	decision, err := Load(readSchema(t), []byte("places: {Ur: {theographic_id: rec1, openbible: a6cf75c, leave_out: [site]}}"))
	require.NoError(t, err)
	assert.Equal(t, map[string]Place{"Ur": {
		TheographicID: OneOrMore{"rec1"},
		OpenBible:     "a6cf75c",
		LeaveOut:      []string{"site"},
	}}, decision.Places)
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
