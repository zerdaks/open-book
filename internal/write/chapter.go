package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

// newChapter returns the chapter's own note by file name, such as "genesis-11". It makes none yet.
func newChapter(_ *sources.Sources, _ *decisions.Decisions, _ model.Chapter, _ bible.Chapter) (map[string]model.Chapter, error) {
	return map[string]model.Chapter{}, nil
}
