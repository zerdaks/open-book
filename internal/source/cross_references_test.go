package source

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const crossReferencesHeader = "From Verse\tTo Verse\tVotes\t#www.openbible.info CC-BY 2026-12-14\n"

func TestReadCrossReferences(t *testing.T) {
	crossReferences, err := ReadCrossReferences(zipFile(t, "cross_references.txt", crossReferencesHeader+
		"Gen.12.1\tGen.15.7\t14\n"+
		"Gen.12.1\tPs.45.10-Ps.45.11\t-8\n"+
		"3John.1.15\t3John.1.15-3John.1.15\t2\n"))
	require.NoError(t, err)

	assert.Equal(t, []CrossReference{
		{From: "Gen.12.1", ToFirst: "Gen.15.7", ToLast: "Gen.15.7", Votes: 14},
		{From: "Gen.12.1", ToFirst: "Ps.45.10", ToLast: "Ps.45.11", Votes: -8},
		{From: "3John.1.14", ToFirst: "3John.1.14", ToLast: "3John.1.14", Votes: 2},
	}, crossReferences)
}

func TestReadCrossReferences_Refuses(t *testing.T) {
	for name, text := range map[string]string{
		"no header":      "Gen.12.1\tGen.15.7\t14\n",
		"a blank line":   crossReferencesHeader + "\n",
		"no votes":       crossReferencesHeader + "Gen.12.1\tGen.15.7\n",
		"votes in words": crossReferencesHeader + "Gen.12.1\tGen.15.7\tmany\n",
	} {
		_, err := ReadCrossReferences(zipFile(t, "cross_references.txt", text))
		require.ErrorContains(t, err, "cross-references.zip", name)
	}
}

func TestReadCrossReferences_BadArchive(t *testing.T) {
	for name, archive := range map[string][]byte{
		"not a zip":     []byte(crossReferencesHeader),
		"no file in it": zipFile(t, "other.txt", crossReferencesHeader),
	} {
		_, err := ReadCrossReferences(archive)
		require.ErrorContains(t, err, "cross-references.zip", name)
	}
}

// zipFile returns a zip archive that holds one file.
func zipFile(t *testing.T, name, text string) []byte {
	t.Helper()

	var archive bytes.Buffer

	writer := zip.NewWriter(&archive)

	file, err := writer.Create(name)
	require.NoError(t, err)

	_, err = file.Write([]byte(text))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return archive.Bytes()
}
