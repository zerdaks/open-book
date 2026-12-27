package decision

import (
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
)

type Event struct {
	TheographicID OneOrMore   `json:"theographic_id,omitzero" yaml:"theographic_id"`
	Wikipedia     string      `json:"wikipedia,omitzero"      yaml:"wikipedia"`
	Verses        []string    `json:"verses,omitzero"         yaml:"verses"` // "[[genesis-15#^v7|Genesis 15:7–21]]"
	Wikidata      string      `json:"wikidata,omitzero"       yaml:"wikidata"`
	Certainty     string      `json:"certainty,omitzero"      yaml:"certainty"`
	PartOf        string      `json:"part_of,omitzero"        yaml:"part_of"`     // "[[exodus-from-egypt]]"
	Participant   []string    `json:"participant,omitzero"    yaml:"participant"` // "[[abraham]]"
	Location      []string    `json:"location,omitzero"       yaml:"location"`    // "[[ur-city]]"
	TimePeriod    string      `json:"time_period,omitzero"    yaml:"time_period"` // "[[lifetime-of-abraham]]"
	Follows       string      `json:"follows,omitzero"        yaml:"follows"`     // "[[birth-of-terah]]"
	Choose        EventChoice `json:"choose,omitzero"         yaml:"choose"`
}

// EventChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type EventChoice struct {
	PartOf      []string `json:"part_of,omitzero"       yaml:"part_of"`
	Participant []string `json:"participant,omitzero"   yaml:"participant"`
	Location    []string `json:"location,omitzero"      yaml:"location"`
	TimePeriod  []string `json:"time_period,omitzero"   yaml:"time_period"`
	Follows     []string `json:"follows,omitzero"       yaml:"follows"`
	PointInTime []string `json:"point_in_time,omitzero" yaml:"point_in_time"`
	StartTime   []string `json:"start_time,omitzero"    yaml:"start_time"`
	EndTime     []string `json:"end_time,omitzero"      yaml:"end_time"`
}

// HasVersesIn returns true if any of the event's own verses are in the chapter. An event that is
// in Theographic has none of its own.
func (e Event) HasVersesIn(chapter bible.Chapter) bool {
	for _, verse := range e.Verses {
		if strings.HasPrefix(verse, "[["+chapter.String()+"#") {
			return true
		}
	}

	return false
}
