package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

func TestNewPeople(t *testing.T) {
	all := &notes.Notes{People: map[string]model.Person{
		"adah":    {Aliases: model.Aliases{"Adah"}},
		"terah":   {Aliases: model.Aliases{"Terah"}, VerseCount: 10},
		"nahor-2": {Aliases: model.Aliases{"Nahor"}, VerseCount: 10},
		"nahor-1": {Aliases: model.Aliases{"nahor"}, VerseCount: 10},
		"abraham": {Aliases: model.Aliases{"Abraham", "Abram"}, VerseCount: 277},
	}}

	assert.Equal(t, List{[]Entry{
		{"Abraham", "/people/abraham/", 277},
		{"nahor", "/people/nahor-1/", 10}, // the same name, so by link
		{"Nahor", "/people/nahor-2/", 10},
		{"Terah", "/people/terah/", 10},
		{"Adah", "/people/adah/", 0}, // no count
	}}, NewPeople(all))
}

func TestNewPlaces(t *testing.T) {
	all := &notes.Notes{Places: map[string]model.Place{
		"canaan-land": {Aliases: model.Aliases{"Canaan (land)"}, VerseCount: 76},
		"babylon":     {Aliases: model.Aliases{"Babylon"}, VerseCount: 257},
	}}

	assert.Equal(t, List{[]Entry{
		{"Babylon", "/places/babylon/", 257},
		{"Canaan (land)", "/places/canaan-land/", 76},
	}}, NewPlaces(all))
}

func TestNewGroups(t *testing.T) {
	all := &notes.Notes{Groups: map[string]model.Group{
		"hebrews":   {Aliases: model.Aliases{"Hebrews"}},
		"chaldeans": {Aliases: model.Aliases{"Chaldeans"}},
	}}

	assert.Equal(t, List{[]Entry{
		{Name: "Chaldeans", Href: "/groups/chaldeans/"},
		{Name: "Hebrews", Href: "/groups/hebrews/"},
	}}, NewGroups(all))
}

func TestList_NoEntries(t *testing.T) {
	empty := List{[]Entry{}} // not nil

	assert.Equal(t, empty, NewPeople(&notes.Notes{}))
	assert.Equal(t, empty, NewPlaces(&notes.Notes{}))
	assert.Equal(t, empty, NewGroups(&notes.Notes{}))
}
