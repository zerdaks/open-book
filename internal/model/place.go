package model

type Place struct {
	Aliases              Aliases   `yaml:"aliases"`
	InstanceOf           string    `yaml:"instance_of"`
	LocatedIn            Link      `yaml:"located_in"`
	SaidToBeTheSameAs    []Link    `yaml:"said_to_be_the_same_as"`
	PlaceType            []string  `yaml:"place_type"`
	CoordinateLocation   []float64 `yaml:"coordinate_location"`
	CoordinateConfidence int       `yaml:"coordinate_confidence"`
	VerseCount           int       `yaml:"verse_count"`
	Sources              []string  `yaml:"sources"`
	Certainty            string    `yaml:"certainty"`
	Wikidata             string    `yaml:"wikidata"`
	TheographicID        []string  `yaml:"theographic_id"`
	TIPNRID              string    `yaml:"tipnr_id"`
}

// HasSite reports whether the place has coordinates.
func (p Place) HasSite() bool {
	return len(p.CoordinateLocation) > 0
}
