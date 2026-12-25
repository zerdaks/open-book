package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadTheographicPeople(t *testing.T) {
	people, err := ReadTheographicPeople([]byte(`[
		{"id": "rec1", "createdTime": "not kept", "fields": {
			"name": "Judas", "displayTitle": "Judas (Iscariot)", "alsoCalled": "Judah,Jude", "surname": "Iscariot",
			"gender": "Male", "birthYear": "-5", "deathYear": "30", "birthPlace": ["recBorn"], "deathPlace": ["recDied"],
			"father": ["recFather"], "mother": ["recMother"], "partners": ["recPartner"], "siblings": ["recSibling"],
			"halfSiblingsSameFather": ["recHalf1", "recHalf2"], "halfSiblingsSameMother": ["recHalf3"],
			"memberOf": ["recGroup"], "verses": ["recVerse1", "recVerse2"], "verseCount": 2}},
		{"id": "rec2", "fields": {"name": "Adah", "displayTitle": "Adah", "gender": "Female", "verses": ["recVerse3"]}},
		{"id": "recFather"}, {"id": "recMother"}, {"id": "recPartner"}, {"id": "recSibling"},
		{"id": "recHalf1"}, {"id": "recHalf2"}, {"id": "recHalf3"}
	]`))
	require.NoError(t, err)

	assert.Equal(t, []TheographicPerson{
		{ID: "rec1", Fields: TheographicPersonFields{
			Name:                   "Judas",
			DisplayTitle:           "Judas (Iscariot)",
			AlsoCalled:             "Judah,Jude",
			Surname:                "Iscariot",
			Gender:                 "Male",
			BirthYear:              "-5",
			DeathYear:              "30",
			BirthPlace:             []string{"recBorn"},
			DeathPlace:             []string{"recDied"},
			Father:                 []string{"recFather"},
			Mother:                 []string{"recMother"},
			Partners:               []string{"recPartner"},
			Siblings:               []string{"recSibling"},
			HalfSiblingsSameFather: []string{"recHalf1", "recHalf2"},
			HalfSiblingsSameMother: []string{"recHalf3"},
			MemberOf:               []string{"recGroup"},
			Verses:                 []string{"recVerse1", "recVerse2"},
		}},
		{ID: "rec2", Fields: TheographicPersonFields{
			Name: "Adah", DisplayTitle: "Adah", Gender: "Female", Verses: []string{"recVerse3"},
		}},
		{ID: "recFather"}, {ID: "recMother"}, {ID: "recPartner"}, {ID: "recSibling"},
		{ID: "recHalf1"}, {ID: "recHalf2"}, {ID: "recHalf3"},
	}, people)
}

func TestReadTheographicPeople_Refuses(t *testing.T) {
	for name, file := range map[string]string{
		"an empty file":        "",
		"not a list":           `{"id": "rec1"}`,
		"a father, not a list": `[{"id": "rec1", "fields": {"father": "recFather"}}]`,
	} {
		_, err := ReadTheographicPeople([]byte(file))
		require.ErrorContains(t, err, "theographic-people.json", name)
	}
}

func TestReadTheographicPeople_FamilyLinksAreToPeople(t *testing.T) {
	for _, field := range []string{"father", "mother", "partners", "siblings", "halfSiblingsSameFather", "halfSiblingsSameMother"} {
		_, err := ReadTheographicPeople([]byte(`[{"id": "rec1", "fields": {"` + field + `": ["rec2", "rec3"]}}, {"id": "rec2"}]`))
		require.ErrorIs(t, err, errNoPerson, field)
		require.EqualError(t, err, `theographic-people.json: rec1: family link to a person who is not in the file: "rec3"`, field)
	}
}
