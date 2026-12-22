package notes

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
)

func TestCheck(t *testing.T) {
	notes, err := Load(os.DirFS("../../vault"))
	require.NoError(t, err)
	require.NoError(t, notes.Check())
}

func TestCheck_VerseLinksAreReal(t *testing.T) {
	text := func(links ...model.Link) model.ChapterText {
		return model.ChapterText{Verses: []model.Verse{{Number: 1, ID: "v1", Links: links}}}
	}

	chapters := func(link model.Link) *Notes {
		return &Notes{Chapters: map[string]model.Chapter{"genesis-11": {Text: text()}, "genesis-12": {Text: text(link)}}}
	}

	require.NoError(t, chapters(model.Link{Note: "genesis-11", Verse: "v1"}).Check())
	require.NoError(t, chapters(model.Link{Note: "acts-7", Verse: "v4"}).Check(), "has no note yet")

	event := chapters(model.Link{})
	event.Events = map[string]model.Event{"babel": {Verses: []string{"[[genesis-11#^v45|Genesis 11:45]]"}}}

	border := chapters(model.Link{})
	border.Borders = map[string]model.Border{"shinar-1": {Verses: []string{"[[genesis-11#^v45|Genesis 11:45]]"}}}

	tests := map[string]*Notes{
		"chapter":       chapters(model.Link{Note: "genesis-11", Verse: "v45"}),
		"not a chapter": chapters(model.Link{Note: "abraham", Verse: "v1"}),
		"event":         event,
		"border":        border,
	}

	for name, notes := range tests {
		require.ErrorIs(t, notes.Check(), errVerseLink, name)
	}
}

func TestCheck_DatesFollowInOrder(t *testing.T) {
	events := func(year int) *Notes {
		return &Notes{Events: map[string]model.Event{
			"birth-of-serug": {PointInTime: -2000},
			"birth-of-nahor": {PointInTime: year, Follows: "[[birth-of-serug]]"},
		}}
	}

	require.NoError(t, events(-1970).Check())
	require.NoError(t, events(0).Check(), "has no date")
	require.ErrorIs(t, events(-2030).Check(), errFollows)

	periods := &Notes{Periods: map[string]model.Period{
		"exodus":   {StartTime: -1446},
		"conquest": {StartTime: -1500, Follows: "[[exodus]]"},
	}}
	require.ErrorIs(t, periods.Check(), errFollows)
}

func TestCheck_LinksAreToTheRightType(t *testing.T) {
	const person, place = "[[nahor]]", "[[haran-city]]"

	people := map[string]model.Person{
		"father":         {Father: place},
		"mother":         {Mother: place},
		"spouse":         {Spouse: []string{place}},
		"sibling":        {Sibling: []string{place}},
		"place_of_birth": {PlaceOfBirth: person},
		"place_of_death": {PlaceOfDeath: person},
	}
	places := map[string]model.Place{
		"located_in":             {LocatedIn: person},
		"said_to_be_the_same_as": {SaidToBeTheSameAs: []string{person}},
	}

	notes := func() *Notes {
		return &Notes{
			People: map[string]model.Person{"nahor": {}},
			Places: map[string]model.Place{"haran-city": {}},
		}
	}

	for property, terah := range people {
		wrong := notes()
		wrong.People["terah"] = terah
		require.ErrorIs(t, wrong.Check(), errWrongType, property)
	}

	for property, ur := range places {
		wrong := notes()
		wrong.Places["ur"] = ur
		require.ErrorIs(t, wrong.Check(), errWrongType, property)
	}

	right := notes()
	right.People["terah"] = model.Person{Father: person, Mother: "[[nobody]]", PlaceOfDeath: place}
	require.NoError(t, right.Check())
}

func TestCheck_LinksAreOnBothNotes(t *testing.T) {
	abraham := model.Person{Spouse: []string{"[[sarah]]"}}
	sarah := model.Person{Spouse: []string{"[[abraham]]"}}

	require.NoError(t, (&Notes{People: map[string]model.Person{"abraham": abraham, "sarah": sarah}}).Check())
	require.NoError(t, (&Notes{People: map[string]model.Person{"abraham": abraham}}).Check(), "sarah has no note yet")

	tests := map[string]*Notes{
		"spouse":  {People: map[string]model.Person{"abraham": abraham, "sarah": {}}},
		"sibling": {People: map[string]model.Person{"abraham": {Sibling: []string{"[[nahor]]"}}, "nahor": {}}},
		"place":   {Places: map[string]model.Place{"babel": {SaidToBeTheSameAs: []string{"[[babylon]]"}}, "babylon": {}}},
	}

	for name, notes := range tests {
		require.ErrorIs(t, notes.Check(), errOneSided, name)
	}
}

func TestCheck_BorderPlacesHaveNotes(t *testing.T) {
	border := func(region, place string) *Notes {
		return &Notes{
			Places:  map[string]model.Place{"canaan": {}, "sidon": {}},
			Borders: map[string]model.Border{"border-of-canaan": {BorderOf: region, BorderPlaces: []string{place}}},
		}
	}

	require.NoError(t, border("[[canaan]]", "[[sidon]]").Check())
	require.ErrorIs(t, border("[[canaan]]", "[[gaza]]").Check(), errNoPlace)
	require.ErrorIs(t, border("[[shinar]]", "[[sidon]]").Check(), errNoPlace)
}

func TestCheck_BorderStylesDiffer(t *testing.T) {
	borders := func(region string, style int) *Notes {
		return &Notes{
			Places: map[string]model.Place{"canaan": {}, "shinar": {}},
			Borders: map[string]model.Border{
				"border-in-genesis": {BorderOf: "[[canaan]]", Style: 1},
				"border-in-numbers": {BorderOf: region, Style: style},
			},
		}
	}

	require.NoError(t, borders("[[canaan]]", 2).Check())
	require.NoError(t, borders("[[shinar]]", 1).Check())
	require.ErrorIs(t, borders("[[canaan]]", 1).Check(), errStyle)
}
