package decision

type Group struct {
	TheographicID OneOrMore   `json:"theographic_id,omitzero" yaml:"theographic_id"`
	TIPNRID       string      `json:"tipnr_id,omitzero"       yaml:"tipnr_id"`
	Wikidata      string      `json:"wikidata,omitzero"       yaml:"wikidata"`
	Certainty     string      `json:"certainty,omitzero"      yaml:"certainty"`
	PartOf        string      `json:"part_of,omitzero"        yaml:"part_of"` // "[[nation-of-israel]]"
	Choose        GroupChoice `json:"choose,omitzero"         yaml:"choose"`
}

// GroupChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type GroupChoice struct {
	PartOf []string `json:"part_of,omitzero" yaml:"part_of"`
}
