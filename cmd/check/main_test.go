package main

import (
	"bytes"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_RealFiles(t *testing.T) {
	var stdout bytes.Buffer

	require.NoError(t, run(nil, &stdout, os.DirFS("../../vault"), os.DirFS("../../docs/decisions")))
	assert.Equal(t, "vault and docs/decisions: no problems\n", stdout.String())
}

func TestRun_Usage(t *testing.T) {
	require.ErrorIs(t, run([]string{"vault"}, nil, nil, nil), errUsage)
}

func TestRun_Problems(t *testing.T) {
	const lot = "---\naliases: [Lot]\ninstance_of: person\nsources: [TIPNR]\nwikidata: Q1\n"

	tests := map[string]struct {
		note, decisions string
		want            []string
	}{
		"a bad note": {
			note: "---\naliases: [Lot]\n---\n",
			want: []string{"vault: ", "people/lot.md", "missing properties 'instance_of', 'sources'"},
		},
		"notes that disagree": {
			note: lot + "father: \"[[lot]]\"\n---\n",
			want: []string{"vault: lot: is their own ancestor"},
		},
		"bad notes and bad decisions": {
			note:      "Lot\n",
			decisions: "links: {4: [Abram: Abrham]}",
			want:      []string{"vault: "},
		},
		"bad decisions": {
			note:      lot + "---\n",
			decisions: "people: {Lot: {theographic_id: rec1, nickname: L}}",
			want:      []string{"docs/decisions: genesis-11.yaml", "'nickname' not allowed"},
		},
		"decisions that disagree": {
			note:      lot + "---\n",
			decisions: "links: {4: [Abram: Abrham]}",
			want:      []string{`docs/decisions: genesis-11: verse 4: no entry for the name: "Abrham"`},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var stdout bytes.Buffer

			err := run(nil, &stdout,
				fstest.MapFS{"people/lot.md": {Data: []byte(test.note)}},
				fstest.MapFS{"genesis-11.yaml": {Data: []byte(test.decisions)}})

			for _, want := range test.want {
				require.ErrorContains(t, err, want)
			}

			assert.Empty(t, stdout.String())
		})
	}
}
