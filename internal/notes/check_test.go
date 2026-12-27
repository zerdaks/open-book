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
		return model.ChapterText{Verses: []model.Verse{{Number: "1", ID: "v1", Links: links}}}
	}

	chapters := func(link model.Link) *Notes {
		return &Notes{Chapters: map[string]model.Chapter{"genesis-11": {Text: text()}, "genesis-12": {Text: text(link)}}}
	}

	require.NoError(t, chapters(model.Link{Note: "genesis-11", Verse: "v1", Text: "Genesis 11:1"}).Check())
	require.NoError(t, chapters(model.Link{Note: "acts-7", Verse: "v4", Text: "Acts 7:4"}).Check(), "has no note yet")

	event := chapters(model.Link{})
	event.Events = map[string]model.Event{"babel": {Verses: []model.Link{{Note: "genesis-11", Verse: "v45", Text: "Genesis 11:45"}}}}

	border := chapters(model.Link{})
	border.Borders = map[string]model.Border{"shinar-1": {Verses: []model.Link{{Note: "genesis-11", Verse: "v45", Text: "Genesis 11:45"}}}}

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

func TestCheck_VerseLinksShowTheirVerse(t *testing.T) {
	tests := map[string]struct {
		text string
		want error
	}{
		"verse":           {"Genesis 11:3", nil},
		"range":           {"Genesis 11:3–4", nil},
		"another verse":   {"Genesis 11:2", errVerseText},
		"longer number":   {"Genesis 11:31", errVerseText},
		"another book":    {"Exodus 11:3", errVerseText},
		"no text":         {"", errVerseText},
		"verse not first": {"see Genesis 11:3", errVerseText},
	}

	for name, test := range tests {
		// Genesis 11 has no note, so only the text can be wrong.
		link := model.Link{Note: "genesis-11", Verse: "v3", Text: test.text}
		verse := model.Verse{Number: "1", ID: "v1", Links: []model.Link{link}}

		notes := map[string]*Notes{
			"chapter": {Chapters: map[string]model.Chapter{"genesis-12": {Text: model.ChapterText{Verses: []model.Verse{verse}}}}},
			"cross-reference": {Chapters: map[string]model.Chapter{"genesis-12": {Text: model.ChapterText{
				CrossReferences: []model.CrossReference{{Verse: "1", Link: link}},
			}}}},
			"event": {Events: map[string]model.Event{"babel": {Verses: []model.Link{link}}}},
			"border": {
				Places:  map[string]model.Place{"shinar": {}},
				Borders: map[string]model.Border{"shinar-genesis-11-3": {BorderOf: model.Link{Note: "shinar"}, Verses: []model.Link{link}}},
			},
		}

		for kind, n := range notes {
			require.ErrorIs(t, n.Check(), test.want, "%s: %s", kind, name)
		}
	}
}

func TestCheck_VerseRangesAreReal(t *testing.T) {
	tests := map[string]struct {
		link model.Link
		want error
	}{
		"real":                    {model.Link{Note: "genesis-11", Verse: "v1", Text: "Genesis 11:1–2"}, nil},
		"ends on a missing verse": {model.Link{Note: "genesis-11", Verse: "v1", Text: "Genesis 11:1–99"}, errVerseLink},
		"backwards":               {model.Link{Note: "genesis-11", Verse: "v2", Text: "Genesis 11:2–1"}, errBackwards},
		"no note yet":             {model.Link{Note: "acts-7", Verse: "v2", Text: "Acts 7:2–99"}, nil},
		"no note yet, backwards":  {model.Link{Note: "acts-7", Verse: "v4", Text: "Acts 7:4–2"}, errBackwards},
		"next chapter":            {model.Link{Note: "genesis-10", Verse: "v1", Text: "Genesis 10:1–11:2"}, nil},
		"next chapter, missing":   {model.Link{Note: "genesis-10", Verse: "v1", Text: "Genesis 10:1–11:99"}, errVerseLink},
		"next chapter, no note":   {model.Link{Note: "genesis-11", Verse: "v1", Text: "Genesis 11:1–12:99"}, nil},
		"another book":            {model.Link{Note: "genesis-11", Verse: "v1", Text: "Genesis 11:1–Exodus 1:99"}, nil},
	}

	chapter := model.Chapter{Text: model.ChapterText{Verses: []model.Verse{{ID: "v1"}, {ID: "v2"}}}}

	for name, test := range tests {
		notes := &Notes{
			Chapters: map[string]model.Chapter{"genesis-11": chapter},
			Events:   map[string]model.Event{"babel": {Verses: []model.Link{test.link}}},
		}
		require.ErrorIs(t, notes.Check(), test.want, name)
	}
}

func TestCheck_EventsFollowInOrder(t *testing.T) {
	events := func(year model.Year) *Notes {
		return &Notes{Events: map[string]model.Event{
			"birth-of-serug": {Wikidata: "Q1", PointInTime: -2000},
			"birth-of-nahor": {Wikidata: "Q2", PointInTime: year, Follows: model.Link{Note: "birth-of-serug"}},
		}}
	}

	require.NoError(t, events(-1970).Check())
	require.NoError(t, events(0).Check(), "has no date")
	require.ErrorIs(t, events(-2030).Check(), errFollows)
}

func TestCheck_PeriodsFollowInOrder(t *testing.T) {
	periods := func(year model.Year) *Notes {
		return &Notes{Periods: map[string]model.Period{
			"exodus":   {Wikidata: "Q1", StartTime: -1446},
			"conquest": {Wikidata: "Q2", StartTime: year, Follows: model.Link{Note: "exodus"}},
		}}
	}

	require.NoError(t, periods(-1406).Check())
	require.NoError(t, periods(0).Check(), "has no date")
	require.ErrorIs(t, periods(-1500).Check(), errFollows)
}

func TestCheck_LinksAreToTheRightType(t *testing.T) {
	person, place := model.Link{Note: "nahor"}, model.Link{Note: "haran-city"}

	people := map[string]model.Person{
		"father":         {Father: place},
		"mother":         {Mother: place},
		"spouse":         {Spouse: []model.Link{place}},
		"sibling":        {Sibling: []model.Link{place}},
		"place_of_birth": {PlaceOfBirth: person},
		"place_of_death": {PlaceOfDeath: person},
	}
	places := map[string]model.Place{
		"located_in":             {LocatedIn: person},
		"said_to_be_the_same_as": {SaidToBeTheSameAs: []model.Link{person}},
	}

	notes := func() *Notes {
		return &Notes{
			People: map[string]model.Person{"nahor": {Wikidata: "Q1"}},
			Places: map[string]model.Place{"haran-city": {Wikidata: "Q2"}},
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
	right.People["terah"] = model.Person{Father: person, Mother: model.Link{Note: "nobody"}, PlaceOfDeath: place}
	require.NoError(t, right.Check())
}

func TestCheck_GroupEventAndPeriodLinks(t *testing.T) {
	person, place, group := model.Link{Note: "terah"}, model.Link{Note: "ur"}, model.Link{Note: "hebrews"}
	event, period := model.Link{Note: "flood"}, model.Link{Note: "exile"}

	notes := func() *Notes {
		return &Notes{
			People:  map[string]model.Person{"terah": {Wikidata: "Q1"}},
			Places:  map[string]model.Place{"ur": {Wikidata: "Q2"}},
			Groups:  map[string]model.Group{"hebrews": {Wikidata: "Q3"}},
			Events:  map[string]model.Event{"flood": {Wikidata: "Q4"}},
			Periods: map[string]model.Period{"exile": {Wikidata: "Q5"}},
		}
	}

	wrong := map[string]func(n *Notes){
		"member_of":             func(n *Notes) { n.People["x"] = model.Person{MemberOf: []model.Link{place}} },
		"part_of, a group's":    func(n *Notes) { n.Groups["x"] = model.Group{PartOf: event} },
		"part_of, an event's":   func(n *Notes) { n.Events["x"] = model.Event{PartOf: group} },
		"participant, event's":  func(n *Notes) { n.Events["x"] = model.Event{Participant: []model.Link{person, place}} },
		"participant, period's": func(n *Notes) { n.Periods["x"] = model.Period{Participant: []model.Link{group, place}} },
		"location":              func(n *Notes) { n.Events["x"] = model.Event{Location: []model.Link{person}} },
		"time_period":           func(n *Notes) { n.Events["x"] = model.Event{TimePeriod: event} },
		"follows, an event's":   func(n *Notes) { n.Events["x"] = model.Event{Follows: period} },
		"follows, a period's":   func(n *Notes) { n.Periods["x"] = model.Period{Follows: event} },
	}
	for name, add := range wrong {
		n := notes()
		add(n)

		err := n.Check()
		require.ErrorIs(t, err, errWrongType, name)
		require.ErrorContains(t, err, "x: "+errWrongType.Error(), name)
	}

	right := notes()
	right.People["x"] = model.Person{MemberOf: []model.Link{group}}
	right.Groups["y"] = model.Group{PartOf: group}
	right.Events["z"] = model.Event{
		PartOf: event, Participant: []model.Link{person, group, {Note: "nobody"}}, Location: []model.Link{place},
		TimePeriod: period, Follows: event,
	}
	right.Periods["w"] = model.Period{Participant: []model.Link{person, group}, Follows: period}
	require.NoError(t, right.Check())
}

func TestCheck_NoOneIsTheirOwnAncestor(t *testing.T) {
	abraham, sarah, isaac, jacob := model.Link{Note: "abraham"}, model.Link{Note: "sarah"}, model.Link{Note: "isaac"}, model.Link{Note: "jacob"}

	loops := map[string]map[string]model.Person{
		"their own father": {"abraham": {Father: abraham}},
		"longer":           {"abraham": {Wikidata: "Q1", Father: jacob}, "isaac": {Wikidata: "Q2", Father: abraham}, "jacob": {Wikidata: "Q3", Father: isaac}},
		"through a mother": {"sarah": {Wikidata: "Q1", Father: isaac}, "isaac": {Wikidata: "Q2", Father: abraham, Mother: sarah}},
	}
	for name, people := range loops {
		require.ErrorIs(t, (&Notes{People: people}).Check(), errLoop, name)
	}

	// Jacob reaches Terah through both of Isaac's parents.
	terah := model.Link{Note: "terah"}
	twice := &Notes{People: map[string]model.Person{
		"terah":   {Wikidata: "Q1"},
		"abraham": {Wikidata: "Q2", Father: terah},
		"sarah":   {Wikidata: "Q3", Father: terah},
		"isaac":   {Wikidata: "Q4", Father: abraham, Mother: sarah},
		"jacob":   {Wikidata: "Q5", Father: isaac},
	}}
	require.NoError(t, twice.Check())
}

func TestCheck_NoEventIsPartOfItself(t *testing.T) {
	verses := []model.Link{{Note: "genesis-7", Verse: "v1", Text: "Genesis 7:1"}}
	event := func(id, partOf string) model.Event {
		return model.Event{Wikidata: id, PartOf: model.Link{Note: partOf}, Verses: verses}
	}

	loops := map[string]map[string]model.Event{
		"itself":          {"flood": event("Q1", "flood")},
		"each other":      {"flood": event("Q1", "ark"), "ark": event("Q2", "flood")},
		"longer":          {"flood": event("Q1", "altar"), "ark": event("Q2", "flood"), "altar": event("Q3", "ark")},
		"above the first": {"altar": event("Q1", "ark"), "ark": event("Q2", "flood"), "flood": event("Q3", "ark")},
	}
	for name, events := range loops {
		require.ErrorIs(t, (&Notes{Events: events}).Check(), errPartLoop, name)
	}

	right := &Notes{Events: map[string]model.Event{"flood": event("Q1", "no-note-yet"), "ark": event("Q2", "flood"), "altar": event("Q3", "ark")}}
	require.NoError(t, right.Check())
}

func TestCheck_LinksAreOnBothNotes(t *testing.T) {
	abraham := model.Person{Wikidata: "Q1", Spouse: []model.Link{{Note: "sarah"}}}
	sarah := model.Person{Wikidata: "Q2", Spouse: []model.Link{{Note: "abraham"}}}

	require.NoError(t, (&Notes{People: map[string]model.Person{"abraham": abraham, "sarah": sarah}}).Check())
	require.NoError(t, (&Notes{People: map[string]model.Person{"abraham": abraham}}).Check(), "sarah has no note yet")

	tests := map[string]*Notes{
		"spouse":  {People: map[string]model.Person{"abraham": abraham, "sarah": {Wikidata: "Q2"}}},
		"sibling": {People: map[string]model.Person{"abraham": {Wikidata: "Q1", Sibling: []model.Link{{Note: "nahor"}}}, "nahor": {Wikidata: "Q2"}}},
		"place":   {Places: map[string]model.Place{"babel": {Wikidata: "Q1", SaidToBeTheSameAs: []model.Link{{Note: "babylon"}}}, "babylon": {Wikidata: "Q2"}}},
	}

	for name, notes := range tests {
		require.ErrorIs(t, notes.Check(), errOneSided, name)
	}
}

func TestCheck_BorderPlacesHaveNotes(t *testing.T) {
	border := func(region, place model.Link) *Notes {
		return &Notes{
			Places:  map[string]model.Place{"canaan": {Wikidata: "Q1"}, "sidon": {Wikidata: "Q2"}},
			Borders: map[string]model.Border{"border-of-canaan": {BorderOf: region, BorderPlaces: []model.Link{place}}},
		}
	}

	require.NoError(t, border(model.Link{Note: "canaan"}, model.Link{Note: "sidon"}).Check())
	require.ErrorIs(t, border(model.Link{Note: "canaan"}, model.Link{Note: "gaza"}).Check(), errNoPlace)
	require.ErrorIs(t, border(model.Link{Note: "shinar"}, model.Link{Note: "sidon"}).Check(), errNoPlace)
}

func TestCheck_BorderStylesDiffer(t *testing.T) {
	borders := func(region model.Link, style int) *Notes {
		return &Notes{
			Places: map[string]model.Place{"canaan": {Wikidata: "Q1"}, "shinar": {Wikidata: "Q2"}},
			Borders: map[string]model.Border{
				"border-in-genesis": {BorderOf: model.Link{Note: "canaan"}, Style: 1},
				"border-in-numbers": {BorderOf: region, Style: style},
			},
		}
	}

	require.NoError(t, borders(model.Link{Note: "canaan"}, 2).Check())
	require.NoError(t, borders(model.Link{Note: "shinar"}, 1).Check())
	require.ErrorIs(t, borders(model.Link{Note: "canaan"}, 1).Check(), errStyle)
}

func TestCheck_IDsDiffer(t *testing.T) {
	lot := model.Person{TheographicID: []string{"rec1", "rec2"}, TIPNRID: "Lot@Gen.11.27", Wikidata: "Q1"}

	right := map[string]*Notes{
		"one shared ID": {Places: map[string]model.Place{
			"babel":   {TheographicID: []string{"rec1"}, TIPNRID: "Babylon@Gen.10.10"},
			"babylon": {TheographicID: []string{"rec2"}, TIPNRID: "Babylon@Gen.10.10"},
		}},
		"one more ID": {People: map[string]model.Person{
			"lot": lot, "haran": {TheographicID: lot.TheographicID, TIPNRID: lot.TIPNRID},
		}},
		"another kind": {
			Places: map[string]model.Place{"chaldea": {TIPNRID: "Chaldea@Gen.11.28"}},
			Groups: map[string]model.Group{"chaldeans": {TIPNRID: "Chaldea@Gen.11.28"}},
		},
	}
	for name, notes := range right {
		require.NoError(t, notes.Check(), name)
	}

	wrong := map[string]*Notes{
		"person": {People: map[string]model.Person{"old": lot, "new": lot}},
		"place":  {Places: map[string]model.Place{"old": {TIPNRID: "Ur@Gen.11.28"}, "new": {TIPNRID: "Ur@Gen.11.28"}}},
		"group":  {Groups: map[string]model.Group{"old": {TIPNRID: "Tribe of Levi"}, "new": {TIPNRID: "Tribe of Levi"}}},
		"event":  {Events: map[string]model.Event{"old": {Wikidata: "Q1"}, "new": {Wikidata: "Q1"}}},
		"period": {Periods: map[string]model.Period{"old": {TheographicID: []string{"rec1"}}, "new": {TheographicID: []string{"rec1"}}}},
	}
	for name, notes := range wrong {
		err := notes.Check()
		require.ErrorIs(t, err, errSameIDs, name)
		require.ErrorContains(t, err, "old", name)
		require.ErrorContains(t, err, "new", name)
	}
}
