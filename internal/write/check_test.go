package write

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/sources"
)

func TestGroupTIPNRIDsAreReal(t *testing.T) {
	allSources := &sources.Sources{TIPNR: map[string]source.TIPNREntry{
		"Chaldea@Gen.11.28-Act": {},
		"Aaron@Exo.4.14-Heb":    {Tribe: "Tribe of Levi"},
	}}

	require.NoError(t, groupTIPNRIDsAreReal(allSources, &decisions.Decisions{Groups: map[string]decision.Group{
		"Chaldeans":     {TIPNRID: "Chaldea@Gen.11.28-Act"},
		"Tribe of Levi": {TIPNRID: "Tribe of Levi"},
		"Apostles":      {TheographicID: []string{"recApostles"}},
	}}))

	_, err := NewNotes(allSources, &decisions.Decisions{Groups: map[string]decision.Group{
		"Chaldeans": {TIPNRID: "Chaldeans@Gen.11.28"},
	}}, model.Chapter{}, bible.Chapter{})
	require.EqualError(t, err, `Chaldeans: tipnr_id is not in TIPNR: "Chaldeans@Gen.11.28"`)
}
