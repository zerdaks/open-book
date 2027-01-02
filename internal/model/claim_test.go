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
		MainSubject: []Link{
			{Note: "genesis-11", Verse: "v9", Text: "Genesis 11:9"},
			{Note: "genesis-10", Verse: "v10", Text: "Genesis 10:10"},
		},
		Explanation:    "Augustine gives Babel its later name.",
		DescribedAtURL: []string{"[A talk on Babel, YouTube](https://www.youtube.com/watch?v=...)"},
		Text:           "==For Babylon means Confusion.==",
	}, claim)
}

func TestClaim_NeedsAShortName(t *testing.T) {
	name := []byte("Babylon means Confusion")
	data := readTestdata(t, "claim.md")

	longest := bytes.Replace(data, name, bytes.Repeat([]byte("a"), 35), 1)
	_, err := LoadNote[Claim](readSchemas(t).Claim, longest)
	require.NoError(t, err)

	tooLong := bytes.Replace(data, name, bytes.Repeat([]byte("a"), 36), 1)
	_, err = LoadNote[Claim](readSchemas(t).Claim, tooLong)
	require.ErrorContains(t, err, "maxLength: got 36, want 35")
}

func TestClaim_NeedsAVerse(t *testing.T) {
	verses := []byte("main_subject: [\"[[genesis-11#^v9|Genesis 11:9]]\", \"[[genesis-10#^v10|Genesis 10:10]]\"]\n")
	data := bytes.Replace(readTestdata(t, "claim.md"), verses, nil, 1)

	_, err := LoadNote[Claim](readSchemas(t).Claim, data)
	require.ErrorContains(t, err, "missing property 'main_subject'")
}

func TestClaim_NeedsAnExplanation(t *testing.T) {
	explanation := []byte("explanation: Augustine gives Babel its later name.\n")
	data := bytes.Replace(readTestdata(t, "claim.md"), explanation, nil, 1)

	_, err := LoadNote[Claim](readSchemas(t).Claim, data)
	require.ErrorContains(t, err, "missing property 'explanation'")
}
