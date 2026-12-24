package decision

type Event struct {
	TheographicID OneOrMore   `validate:"unique" yaml:"theographic_id"`
	Wikipedia     string      `yaml:"wikipedia"`
	Verses        OneOrMore   `validate:"unique" yaml:"verses"` // "Gen.15.7-21"
	Wikidata      string      `yaml:"wikidata"`
	Certainty     string      `yaml:"certainty"`
	Choose        EventChoice `yaml:"choose"`
}

// EventChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type EventChoice struct {
	PartOf      []string `validate:"max=1"  yaml:"part_of"`
	Participant []string `validate:"unique" yaml:"participant"`
	Location    []string `validate:"unique" yaml:"location"`
	TimePeriod  []string `validate:"max=1"  yaml:"time_period"`
	Follows     []string `validate:"max=1"  yaml:"follows"`
	PointInTime []string `validate:"max=0"  yaml:"point_in_time"`
	StartTime   []string `validate:"max=0"  yaml:"start_time"`
	EndTime     []string `validate:"max=0"  yaml:"end_time"`
}
