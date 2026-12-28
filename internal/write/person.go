package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
)

func newPeople(_ *decisions.Decisions, _ bible.Chapter) (map[string]model.Person, error) {
	return map[string]model.Person{}, nil
}
