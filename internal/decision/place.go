package decision

type Place struct {
	TheographicID     OneOrMore   `json:"theographic_id,omitzero"         yaml:"theographic_id"`
	TIPNRID           string      `json:"tipnr_id,omitzero"               yaml:"tipnr_id"`
	Wikidata          string      `json:"wikidata,omitzero"               yaml:"wikidata"`
	Certainty         string      `json:"certainty,omitzero"              yaml:"certainty"`
	Choose            PlaceChoice `json:"choose,omitzero"                 yaml:"choose"`
	OpenBible         string      `json:"openbible,omitzero"              yaml:"openbible"`
	Site              string      `json:"site,omitzero"                   yaml:"site"`
	SaidToBeTheSameAs []string    `json:"said_to_be_the_same_as,omitzero" yaml:"said_to_be_the_same_as"`
}

// PlaceChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PlaceChoice struct {
	LocatedIn          []string `json:"located_in,omitzero"          yaml:"located_in"`
	CoordinateLocation []string `json:"coordinate_location,omitzero" yaml:"coordinate_location"`
}
