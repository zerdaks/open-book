package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

// newGroups returns the notes of the chapter's groups by file name, such as "chaldeans". It makes none yet.
func newGroups(_ *sources.Sources, _ *decisions.Decisions, _ bible.Chapter) (map[string]model.Group, error) {
	return map[string]model.Group{}, nil
}
