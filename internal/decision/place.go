package decision

type Place struct {
	TheographicID     OneOrMore   `validate:"unique" yaml:"theographic_id"`
	TIPNRID           string      `yaml:"tipnr_id"`
	Wikidata          string      `yaml:"wikidata"`
	Certainty         string      `yaml:"certainty"`
	Choose            PlaceChoice `yaml:"choose"`
	OpenBible         string      `yaml:"openbible"`
	Site              string      `yaml:"site"`
	SaidToBeTheSameAs []string    `validate:"unique" yaml:"said_to_be_the_same_as"`
}

// PlaceChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PlaceChoice struct {
	LocatedIn          []string `validate:"max=1" yaml:"located_in"`
	CoordinateLocation []string `validate:"max=0" yaml:"coordinate_location"`
}
