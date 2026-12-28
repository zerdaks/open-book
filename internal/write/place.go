package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
)

func newPlaces(_ *decisions.Decisions, _ bible.Chapter) (map[string]model.Place, error) {
	return map[string]model.Place{}, nil
}
