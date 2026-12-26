package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

// newPlaces returns the notes of the chapter's places by file name, such as "haran-city". It makes none yet.
func newPlaces(_ *sources.Sources, _ *decisions.Decisions, _ bible.Chapter) (map[string]model.Place, error) {
	return map[string]model.Place{}, nil
}
