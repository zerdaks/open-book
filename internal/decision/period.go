package decision

type Period struct {
	TheographicID OneOrMore    `validate:"unique" yaml:"theographic_id"`
	Wikidata      string       `yaml:"wikidata"`
	Certainty     string       `yaml:"certainty"`
	Choose        PeriodChoice `yaml:"choose"`
}

// PeriodChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PeriodChoice struct {
	Participant []string `validate:"unique" yaml:"participant"`
	Follows     []string `validate:"max=1"  yaml:"follows"`
	PointInTime []string `validate:"max=0"  yaml:"point_in_time"`
	StartTime   []string `validate:"max=0"  yaml:"start_time"`
	EndTime     []string `validate:"max=0"  yaml:"end_time"`
}
