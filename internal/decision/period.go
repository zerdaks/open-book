package decision

type Period struct {
	TheographicID OneOrMore `json:"theographic_id,omitzero" yaml:"theographic_id"`
	Wikidata      string    `json:"wikidata,omitzero"       yaml:"wikidata"`
	Certainty     string    `json:"certainty,omitzero"      yaml:"certainty"`
	Participant   []string  `json:"participant,omitzero"    yaml:"participant"` // "[[abraham]]"
	Follows       string    `json:"follows,omitzero"        yaml:"follows"`     // "[[lifetime-of-terah]]"
	LeaveOut      []string  `json:"leave_out,omitzero"      yaml:"leave_out"`
}
