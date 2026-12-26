package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

// newPeriods returns the notes of the chapter's periods by file name, such as "lifetime-of-abraham". It makes none yet.
func newPeriods(_ *sources.Sources, _ *decisions.Decisions, _ bible.Chapter) (map[string]model.Period, error) {
	return map[string]model.Period{}, nil
}
