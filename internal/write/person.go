package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

// newPeople returns the notes of the chapter's people by file name, such as "abraham". It makes none yet.
func newPeople(_ *sources.Sources, _ *decisions.Decisions, _ bible.Chapter) (map[string]model.Person, error) {
	return map[string]model.Person{}, nil
}
