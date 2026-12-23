package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestBordersOf(t *testing.T) {
	border := func(region string, style int, verses ...model.Link) model.Border {
		return model.Border{BorderOf: model.Link{Note: region}, Style: style, Verses: verses}
	}

	numbers := model.Link{Note: "numbers-34", Verse: "v2"}
	all := &Notes{Borders: map[string]model.Border{
		"a": border("canaan", 1, numbers),
		"b": border("canaan", 2, model.Link{Note: "genesis-10", Verse: "v19"}),
		"c": border("canaan", 3, model.Link{Note: "joshua-1", Verse: "v4"}, model.Link{Note: "genesis-10", Verse: "v5"}),
		"d": border("canaan", 4, model.Link{Note: "genesis-9", Verse: "v20"}),
		"e": border("canaan", 5, numbers),
		"f": border("judah", 6, model.Link{Note: "genesis-1", Verse: "v1"}),
	}}

	borders := all.BordersOf("canaan")
	styles := make([]int, 0, len(borders))

	for _, b := range borders {
		styles = append(styles, b.Style)
	}

	assert.Equal(t, []int{4, 3, 2, 1, 5}, styles, "c by its earliest verse, a before e by file name")
	assert.Empty(t, all.BordersOf("shinar"))
}
