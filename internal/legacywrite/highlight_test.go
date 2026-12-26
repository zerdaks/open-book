package legacywrite

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const genesis12Path = "bible/genesis/genesis-12.md"

// writing a chapter again keeps its highlights.
func TestChapter_KeepsHighlights(t *testing.T) {
	files := contents(writeGenesis12(t, genesis12, nil))
	plain := files[genesis12Path]
	files[genesis12Path] = strings.Replace(plain, "So [[abraham|Abram]] departed", "==So [[abraham|Abram]] departed==", 1)
	require.NotEqual(t, plain, files[genesis12Path])

	assert.Equal(t, files, contents(writeGenesis12(t, genesis12, files)))
}

// a highlight that cannot be kept stops the chapter.
func TestChapter_HighlightErrors(t *testing.T) {
	plain := contents(writeGenesis12(t, genesis12, nil))[genesis12Path]

	for _, test := range []struct{ old, replacement, want string }{
		{"So [[", "==So [[", "genesis-12: verse 4: highlight: one is not closed"},
		{"So [[", "==Then== [[", `verse 4: highlight: the text has changed, and "Then" is not in it once`},
		{"\n## Cross-references", "\n6 ==More.== ^v6\n\n## Cross-references", "genesis-12 no longer has verse 6"},
	} {
		changed := strings.Replace(plain, test.old, test.replacement, 1)
		require.NotEqual(t, plain, changed)

		_, err := chapter(t, loadLibrary(t), "genesis-12",
			map[string]string{"genesis-12": genesis12}, map[string]string{genesis12Path: changed})
		require.ErrorContains(t, err, test.want)
	}
}

// highlights stay on their words when the links or the text around them change.
func TestHighlight(t *testing.T) {
	for _, test := range []struct{ name, text, old, want string }{
		{"a later use of a word", "a son and a son", "a son and a ==son==", "a son and a ==son=="},
		{"several, after links", "[[a|A]] and [[b|B]] went out", "A ==and== B ==went== out", "[[a|A]] ==and== [[b|B]] ==went== out"},
		{"exactly a link", "to [[a|Ur]] now", "to ==Ur== now", "to ==[[a|Ur]]== now"},
		{"the whole verse", "[[a|A]] went to [[b|B]]", "==A went to B==", "==[[a|A]] went to [[b|B]]=="},
		{"part of a new link", "from [[ur|Ur of the Chaldeans]] on", "from Ur ==of the Chaldeans on==", "from ==[[ur|Ur of the Chaldeans]] on=="},
		{"ends in a new link", "from [[ur|Ur of the Chaldeans]] on", "==from Ur== of the Chaldeans on", "==from [[ur|Ur of the Chaldeans]]== on"},
		{"changed text", "Now he went out to [[b|B]]", "He ==went out== to B", "Now he ==went out== to [[b|B]]"},
	} {
		got, err := highlight(test.text, test.old)
		require.NoError(t, err, test.name)
		assert.Equal(t, test.want, got, test.name)
	}

	_, err := highlight("from [[ur|Ur of the Chaldeans]]", "from ==Ur== of the ==Chaldeans==")
	assert.ErrorContains(t, err, "two now overlap")
}
