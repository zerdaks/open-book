package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestBordersOf(t *testing.T) {
	border := func(name, region string, verses ...model.Link) model.Border {
		return model.Border{Aliases: model.Aliases{name}, BorderOf: model.Link{Note: region}, Verses: verses}
	}

	numbers := model.Link{Note: "numbers-34", Verse: "v2"}
	all := &Notes{Borders: map[string]model.Border{
		"a": border("a", "canaan", numbers),
		"b": border("b", "canaan", model.Link{Note: "genesis-10", Verse: "v19"}),
		"c": border("c", "canaan", model.Link{Note: "joshua-1", Verse: "v4"}, model.Link{Note: "genesis-10", Verse: "v5"}),
		"d": border("d", "canaan", model.Link{Note: "genesis-9", Verse: "v20"}),
		"e": border("e", "canaan", numbers),
		"f": border("f", "judah", model.Link{Note: "genesis-1", Verse: "v1"}),
	}}

	borders := all.BordersOf("canaan")
	names := make([]string, 0, len(borders))

	for _, b := range borders {
		names = append(names, b.Aliases.Name())
	}

	assert.Equal(t, []string{"d", "c", "b", "a", "e"}, names, "c by its earliest verse, a before e by file name")
	assert.Empty(t, all.BordersOf("shinar"))
}
