package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestNewPeople(t *testing.T) {
	people := map[string]model.Person{
		"adah":    {Aliases: model.Aliases{"Adah"}},
		"terah":   {Aliases: model.Aliases{"Terah"}, VerseCount: 10},
		"nahor-2": {Aliases: model.Aliases{"Nahor"}, VerseCount: 10},
		"nahor-1": {Aliases: model.Aliases{"nahor"}, VerseCount: 10},
		"abraham": {Aliases: model.Aliases{"Abraham", "Abram"}, VerseCount: 277},
	}

	assert.Equal(t, List{[]Entry{
		{"Abraham", []string{"Abram"}, "/people/abraham/", 277},
		{"nahor", []string{}, "/people/nahor-1/", 10}, // the same name, so by link
		{"Nahor", []string{}, "/people/nahor-2/", 10},
		{"Terah", []string{}, "/people/terah/", 10},
		{"Adah", []string{}, "/people/adah/", 0}, // no count
	}}, NewPeople(people))
}

func TestNewPlaces(t *testing.T) {
	places := map[string]model.Place{
		"canaan-land": {Aliases: model.Aliases{"Canaan (land)"}, VerseCount: 76},
		"babylon":     {Aliases: model.Aliases{"Babylon", "Babel"}, VerseCount: 257},
	}

	assert.Equal(t, List{[]Entry{
		{"Babylon", []string{"Babel"}, "/places/babylon/", 257},
		{"Canaan (land)", []string{}, "/places/canaan-land/", 76},
	}}, NewPlaces(places))
}

func TestNewGroups(t *testing.T) {
	groups := map[string]model.Group{
		"hebrews":   {Aliases: model.Aliases{"Hebrews"}},
		"chaldeans": {Aliases: model.Aliases{"Chaldeans", "Chaldean"}},
	}

	assert.Equal(t, List{[]Entry{
		{"Chaldeans", []string{"Chaldean"}, "/groups/chaldeans/", 0},
		{"Hebrews", []string{}, "/groups/hebrews/", 0},
	}}, NewGroups(groups))
}

func TestList_NoEntries(t *testing.T) {
	empty := List{[]Entry{}} // not nil

	assert.Equal(t, empty, NewPeople(nil))
	assert.Equal(t, empty, NewPlaces(nil))
	assert.Equal(t, empty, NewGroups(nil))
}
