package notes

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
)

func TestCheck(t *testing.T) {
	notes, err := Load(os.DirFS("../../vault"))
	require.NoError(t, err)
	require.NoError(t, notes.Check())
}

func TestCheck_VerseLinksAreReal(t *testing.T) {
	text := func(links ...model.Link) model.ChapterText {
		return model.ChapterText{Verses: []model.Verse{{Number: 1, ID: "v1", Links: links}}}
	}

	chapters := func(link model.Link) *Notes {
		return &Notes{Chapters: map[string]model.Chapter{"genesis-11": {Text: text()}, "genesis-12": {Text: text(link)}}}
	}

	require.NoError(t, chapters(model.Link{Note: "genesis-11", Verse: "v1"}).Check())
	require.NoError(t, chapters(model.Link{Note: "acts-7", Verse: "v4"}).Check(), "has no note yet")

	event := chapters(model.Link{})
	event.Events = map[string]model.Event{"babel": {Verses: []string{"[[genesis-11#^v45|Genesis 11:45]]"}}}

	border := chapters(model.Link{})
	border.Borders = map[string]model.Border{"shinar-1": {Verses: []string{"[[genesis-11#^v45|Genesis 11:45]]"}}}

	tests := map[string]*Notes{
		"chapter":       chapters(model.Link{Note: "genesis-11", Verse: "v45"}),
		"not a chapter": chapters(model.Link{Note: "abraham", Verse: "v1"}),
		"event":         event,
		"border":        border,
	}

	for name, notes := range tests {
		require.ErrorIs(t, notes.Check(), errVerseLink, name)
	}
}
