package notes

import (
	"bytes"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

// each rule refuses a file that breaks it.
func TestLoad_Rules(t *testing.T) {
	const empty = "---\n---\n"

	tests := map[string]struct {
		file, data string
		want       error
	}{
		"name is valid":           {"people/Terah.md", empty, errName},
		"folder is known":         {"person/terah.md", empty, errFolder},
		"chapter has a real book": {"bible/genisis-11.md", empty, errChapter},
		"chapter has a number":    {"bible/genesis.md", empty, errChapter},
		"chapter is not 0":        {"bible/genesis-0.md", empty, errChapter},
		"chapter has no zeros":    {"bible/genesis-011.md", empty, errChapter},
		"chapter is in its book":  {"bible/genesis-99.md", empty, errChapter},
		"has properties":          {"people/terah.md", "Terah was 130.\n", errNoProperties},
		"properties are closed":   {"people/terah.md", "---\naliases:\n  - Terah\n", errNoProperties},
		"only chapters have text": {"people/terah.md", empty + "Terah was 130.\n", errText},
	}

	for rule, test := range tests {
		t.Run(rule, func(t *testing.T) {
			_, err := Load(fstest.MapFS{test.file: {Data: []byte(test.data)}})
			require.ErrorIs(t, err, test.want)
		})
	}

	t.Run("chapter text is checked", func(t *testing.T) {
		chapter := "---\naliases:\n  - Genesis 11\n---\n\n2 Wrong number. ^v2\n"

		_, err := Load(fstest.MapFS{"bible/genesis-11.md": {Data: []byte(chapter)}})
		require.ErrorContains(t, err, "verses are not numbered in order")
	})

	t.Run("property links are not to headings", func(t *testing.T) {
		person, err := os.ReadFile("../../vault/people/terah-son-of-nahor.md")
		require.NoError(t, err)

		person = bytes.Replace(person, []byte("[[nahor-son-of-serug]]"), []byte("[[nahor-son-of-serug#Family]]"), 1)

		_, err = Load(fstest.MapFS{"people/terah.md": {Data: person}})
		require.ErrorContains(t, err, "at '/father'")
	})

	t.Run("name is unique", func(t *testing.T) {
		person, err := os.ReadFile("../../vault/people/terah-son-of-nahor.md")
		require.NoError(t, err)

		_, err = Load(fstest.MapFS{"people/haran.md": {Data: person}, "places/haran.md": {}})
		require.ErrorIs(t, err, errSharedName)
	})
}
