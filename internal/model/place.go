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

type PlaceSchema struct {
	Head `yaml:",inline"`

	DependentRequired PlaceDependentRequired `yaml:"dependentRequired"`
	DependentSchemas  PlaceDependentSchemas  `yaml:"dependentSchemas"`
	Properties        PlaceProperties        `yaml:"properties"`
}

type PlaceDependentRequired struct {
	CoordinateConfidence []string `validate:"required,min=1,dive,oneof=coordinate_location" yaml:"coordinate_confidence"`
}

type PlaceDependentSchemas struct {
	CoordinateLocation   Condition `validate:"required" yaml:"coordinate_location"`
	CoordinateConfidence Condition `validate:"required" yaml:"coordinate_confidence"`
}

type PlaceProperties struct {
	Aliases              Property `validate:"required" yaml:"aliases"`
	InstanceOf           Property `validate:"required" yaml:"instance_of"`
	LocatedIn            Property `validate:"required" yaml:"located_in"`
	SaidToBeTheSameAs    Property `validate:"required" yaml:"said_to_be_the_same_as"`
	PlaceType            Property `validate:"required" yaml:"place_type"`
	CoordinateLocation   Property `validate:"required" yaml:"coordinate_location"`
	CoordinateConfidence Property `validate:"required" yaml:"coordinate_confidence"`
	VerseCount           Property `validate:"required" yaml:"verse_count"`
	Sources              Property `validate:"required" yaml:"sources"`
	Certainty            Property `validate:"required" yaml:"certainty"`
	Wikidata             Property `validate:"required" yaml:"wikidata"`
	TheographicID        Property `validate:"required" yaml:"theographic_id"`
	TIPNRID              Property `validate:"required" yaml:"tipnr_id"`
}
