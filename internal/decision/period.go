package decision

type Period struct {
	TheographicID OneOrMore    `yaml:"theographic_id"`
	Wikidata      string       `yaml:"wikidata"`
	Certainty     string       `yaml:"certainty"`
	Choose        PeriodChoice `yaml:"choose"`
}

// PeriodChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PeriodChoice struct {
	Participant []string `yaml:"participant"`
	Follows     []string `yaml:"follows"`
	PointInTime []string `yaml:"point_in_time"`
	StartTime   []string `yaml:"start_time"`
	EndTime     []string `yaml:"end_time"`
}
