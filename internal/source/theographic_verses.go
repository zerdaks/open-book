package source

import (
	"encoding/json"
	"fmt"
)

// TheographicVerse is one verse in Theographic. The lists hold the IDs of its
// other entries, such as "reccdFYIq50NyxNej".
type TheographicVerse struct {
	ID     string                 `json:"id"` // "rec9zZSdb798FoFX8"
	Fields TheographicVerseFields `json:"fields"`
}

type TheographicVerseFields struct {
	OSISRef string   `json:"osisRef"` // "Gen.1.1"
	People  []string `json:"people"`
	Groups  []string `json:"peopleGroups"`
	Places  []string `json:"places"`
	Events  []string `json:"event"`
}

// ReadTheographicVerses reads theographic-verses.json: a list of verses.
func ReadTheographicVerses(file []byte) ([]TheographicVerse, error) {
	var verses []TheographicVerse
	if err := json.Unmarshal(file, &verses); err != nil {
		return nil, fmt.Errorf("theographic-verses.json: %w", err)
	}

	return verses, nil
}
