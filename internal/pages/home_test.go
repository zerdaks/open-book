package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

func TestNewHome(t *testing.T) {
	all := &notes.Notes{
		Chapters: map[string]model.Chapter{"exodus-1": {}, "genesis-11": {}, "genesis-2": {}, "1-samuel-17": {}},
		People:   map[string]model.Person{"terah": {}, "abraham": {}, "sarah": {}, "lot": {}, "nahor": {}},
		Places:   map[string]model.Place{"ur-city": {}, "haran-city": {}, "canaan": {}, "shinar": {}},
		Groups:   map[string]model.Group{"hebrews": {}, "chaldeans": {}, "canaanites": {}},
		Events:   map[string]model.Event{"birth-of-terah": {}, "death-of-terah": {}},
		Periods:  map[string]model.Period{"lifetime-of-terah": {}},
	}

	assert.Equal(t, Home{
		Books: []Book{
			{"Genesis", []Chapter{{2, "/bible/genesis/2/"}, {11, "/bible/genesis/11/"}}},
			{"Exodus", []Chapter{{1, "/bible/exodus/1/"}}},
			{"1 Samuel", []Chapter{{17, "/bible/1-samuel/17/"}}},
		},
		Counts: Counts{People: 5, Places: 4, Groups: 3, Events: 2, Periods: 1},
	}, NewHome(all))
}

func TestNewHome_NoChapters(t *testing.T) {
	assert.Equal(t, []Book{}, NewHome(&notes.Notes{}).Books, "empty, not nil")
}
