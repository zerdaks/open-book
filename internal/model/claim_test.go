package model

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClaim(t *testing.T) {
	claim, err := LoadNote[Claim](readSchemas(t).Claim, readTestdata(t, "claim.md"))
	require.NoError(t, err)
	assert.Equal(t, &Claim{
		Aliases:                       Aliases{"Babylon means Confusion"},
		InstanceOf:                    "claim",
		StatedIn:                      Link{Note: "city-of-god", Text: "City of God"},
		SectionVerseParagraphOrClause: "16.4",
		CitesWork:                     []Link{{Note: "genesis-11", Verse: "v9", Text: "Genesis 11:9"}},
		MainSubject:                   []Link{{Note: "genesis-10", Verse: "v10", Text: "Genesis 10:10"}},
		DescribedAtURL:                []string{"[A talk on Babel, YouTube](https://www.youtube.com/watch?v=...)"},
		Text:                          "==For Babylon means Confusion.==",
	}, claim)
}

func TestClaim_NeedsAVerse(t *testing.T) {
	quoted := []byte("cites_work: [\"[[genesis-11#^v9|Genesis 11:9]]\"]\n")
	about := []byte("main_subject: [\"[[genesis-10#^v10|Genesis 10:10]]\"]\n")
	data := readTestdata(t, "claim.md")

	onlyAbout := bytes.Replace(data, quoted, nil, 1)
	_, err := LoadNote[Claim](readSchemas(t).Claim, onlyAbout)
	require.NoError(t, err)

	onlyQuoted := bytes.Replace(data, about, nil, 1)
	_, err = LoadNote[Claim](readSchemas(t).Claim, onlyQuoted)
	require.NoError(t, err)

	neither := bytes.Replace(onlyAbout, about, nil, 1)
	_, err = LoadNote[Claim](readSchemas(t).Claim, neither)
	require.ErrorContains(t, err, "missing property 'cites_work'")
}
