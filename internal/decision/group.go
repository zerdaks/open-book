package decision

type Group struct {
	TheographicID OneOrMore   `yaml:"theographic_id"`
	TIPNRID       string      `yaml:"tipnr_id"`
	Wikidata      string      `yaml:"wikidata"`
	Certainty     string      `yaml:"certainty"`
	Choose        GroupChoice `yaml:"choose"`
}

// GroupChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type GroupChoice struct {
	PartOf []string `yaml:"part_of"`
}
