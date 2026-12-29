package source

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheographicNames(t *testing.T) {
	for text, want := range map[string]TheographicNames{
		`"Ner,Jehiel"`:                      {"Ner", "Jehiel"},
		`"Zion, Jebus, Salem, City of God"`: {"Zion", "Jebus", "Salem", "City of God"},
		`"Promised Land"`:                   {"Promised Land"},
	} {
		var names TheographicNames
		require.NoError(t, json.Unmarshal([]byte(text), &names), text)
		assert.Equal(t, want, names, text)
	}
}

func TestTheographicNames_Refuses(t *testing.T) {
	var names TheographicNames
	require.ErrorContains(t, json.Unmarshal([]byte(`["Ner"]`), &names), "names: ")
}
