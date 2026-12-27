package decision

type Period struct {
	TheographicID OneOrMore    `json:"theographic_id,omitzero" yaml:"theographic_id"`
	Wikidata      string       `json:"wikidata,omitzero"       yaml:"wikidata"`
	Certainty     string       `json:"certainty,omitzero"      yaml:"certainty"`
	Participant   []string     `json:"participant,omitzero"    yaml:"participant"` // "[[abraham]]"
	Follows       string       `json:"follows,omitzero"        yaml:"follows"`     // "[[lifetime-of-terah]]"
	Choose        PeriodChoice `json:"choose,omitzero"         yaml:"choose"`
}

// PeriodChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PeriodChoice struct {
	Participant []string `json:"participant,omitzero"   yaml:"participant"`
	Follows     []string `json:"follows,omitzero"       yaml:"follows"`
	PointInTime []string `json:"point_in_time,omitzero" yaml:"point_in_time"`
	StartTime   []string `json:"start_time,omitzero"    yaml:"start_time"`
	EndTime     []string `json:"end_time,omitzero"      yaml:"end_time"`
}
