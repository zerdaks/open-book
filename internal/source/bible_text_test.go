package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
)

const header = "The Holy Bible, Berean Standard Bible\t\r\nVerse\tBerean Standard Bible\r\n"

func TestReadBibleText(t *testing.T) {
	verses, err := ReadBibleText([]byte(header +
		"Genesis 12:1\tThen the LORD said to Abram…\r\n" +
		"1 Samuel 31:13\tThen they took their bones…\r\n" +
		"Matthew 17:21\t\r\n"))
	require.NoError(t, err)

	assert.Equal(t, []Verse{
		{bible.Chapter{Book: bible.Book{Name: "Genesis", Code: "Gen", Chapters: 50}, Number: 12}, "1", "Then the LORD said to Abram…"},
		{bible.Chapter{Book: bible.Book{Name: "1 Samuel", Code: "1Sam", Chapters: 31}, Number: 31}, "13", "Then they took their bones…"},
		{bible.Chapter{Book: bible.Book{Name: "Matthew", Code: "Matt", Chapters: 28}, Number: 17}, "21", ""},
	}, verses)
}

func TestReadBibleText_Refuses(t *testing.T) {
	for name, file := range map[string]string{
		"no header":          "Genesis 12:1\tThen the LORD said to Abram…\r\n",
		"no tab":             header + "Genesis 12:1 Then the LORD said to Abram…\r\n",
		"a blank line":       header + "\r\n",
		"no verse number":    header + "Genesis 12\tThen the LORD said to Abram…\r\n",
		"a wrong number":     header + "Genesis 12:1a\tThen the LORD said to Abram…\r\n",
		"an unknown book":    header + "Genisis 12:1\tThen the LORD said to Abram…\r\n",
		"an unknown chapter": header + "Genesis 51:1\tThen the LORD said to Abram…\r\n",
	} {
		_, err := ReadBibleText([]byte(file))
		require.ErrorContains(t, err, "bsb.txt", name)
	}
}
