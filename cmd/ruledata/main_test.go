package main

import (
	"bytes"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	var stdout bytes.Buffer

	require.NoError(t, run(nil, &stdout, fstest.MapFS{
		"docs/briefs/genesis-11.yaml":          {Data: []byte("brief: {chapter: Genesis 11}\n")},
		"docs/decisions/genesis-11.yaml":       {Data: []byte("links: {2: [Shinar: Shinar]}\n")},
		"docs/relations.json":                  {Data: []byte("{\"events\": [\"[[tower-of-babel|Tower of Babel]]\"]}\n")},
		"internal/write/mappings/event.yaml":   {Data: []byte("location: [a]\n")},
		"internal/model/place.schema.yaml":     {Data: []byte("type: object\n")},
		"vault/places/ur-city.md":              {Data: []byte("---\naliases: [Ur (city)]\n---\n\n1 \"Come: [[ur-city|Ur]] {*@ ^v1\n")},
		"vault/bible/genesis/genesis-11.md":    {Data: []byte("---\naliases: [Genesis 11]\n---\n\n1 The \"[[ur-city|Ur]]: {*@ ^v1\n")},
		"docs/chapters.md":                     {Data: []byte("# Chapters\n")},
		"internal/source/inconsistencies.yaml": {Data: []byte("names: []\n")},
	}))
	assert.Equal(t, `docs:
    briefs:
        genesis-11:
            brief:
                chapter: Genesis 11
    decisions:
        genesis-11:
            links:
                2:
                    - Shinar: Shinar
    relations:
        events:
            - '[[tower-of-babel|Tower of Babel]]'
internal:
    model:
        place:
            schema:
                type: object
    write:
        mappings:
            event:
                location:
                    - a
vault:
    bible:
        genesis:
            genesis-11: |
                ---
                aliases: [Genesis 11]
                ---

                1 The "[[ur-city|Ur]]: {*@ ^v1
    places:
        ur-city:
            aliases:
                - Ur (city)
`, stdout.String())
}

func TestRun_EmptyFile(t *testing.T) {
	var stdout bytes.Buffer

	require.NoError(t, run(nil, &stdout, fstest.MapFS{"docs/decisions/genesis-12.yaml": {}}))
	assert.Equal(t, "docs:\n    decisions:\n        genesis-12: null\n", stdout.String())
}

func TestRun_Usage(t *testing.T) {
	require.ErrorIs(t, run([]string{"vault"}, nil, nil), errUsage)
}

func TestRun_BadFile(t *testing.T) {
	var stdout bytes.Buffer

	err := run(nil, &stdout, fstest.MapFS{"vault/people/lot.md": {Data: []byte("---\naliases: [Lot\n---\n")}})

	require.ErrorContains(t, err, "vault/people/lot.md: load: ")
	assert.Empty(t, stdout.String())
}
