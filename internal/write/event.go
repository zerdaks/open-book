package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

// newEvents returns the notes of the chapter's events by file name, such as "birth-of-abraham". It makes none yet.
func newEvents(_ *sources.Sources, _ *decisions.Decisions, _ bible.Chapter) (map[string]model.Event, error) {
	return map[string]model.Event{}, nil
}
