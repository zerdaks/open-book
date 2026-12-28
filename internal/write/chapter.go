package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
)

// newChapter returns the chapter's own note by file name, such as "genesis-11".
func newChapter(_ *decisions.Decisions, _ model.Chapter, _ bible.Chapter) (map[string]model.Chapter, error) {
	return map[string]model.Chapter{}, nil
}
