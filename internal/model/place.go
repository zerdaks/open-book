package model

type Place struct {
	Aliases              Aliases     `yaml:"aliases,omitempty"`
	InstanceOf           string      `yaml:"instance_of,omitempty"`
	LocatedIn            Link        `yaml:"located_in,omitempty"`
	SaidToBeTheSameAs    []Link      `yaml:"said_to_be_the_same_as,omitempty"`
	PlaceType            []string    `yaml:"place_type,omitempty"`
	CoordinateLocation   Coordinates `yaml:"coordinate_location,omitempty,flow"`
	CoordinateConfidence int         `yaml:"coordinate_confidence,omitempty"`
	VerseCount           int         `yaml:"verse_count,omitempty"`
	Sources              []string    `yaml:"sources,omitempty"`
	Certainty            string      `yaml:"certainty,omitempty"`
	Wikidata             string      `yaml:"wikidata,omitempty"`
	TheographicID        []string    `yaml:"theographic_id,omitempty"`
	TIPNRID              string      `yaml:"tipnr_id,omitempty"`
}

// Coordinates is empty for a place with no site, and nil if the note does not say.
type Coordinates []float64

// IsZero makes YAML leave out nil, but not empty.
func (c Coordinates) IsZero() bool {
	return c == nil
}

// HasSite reports whether the place has coordinates.
func (p Place) HasSite() bool {
	return len(p.CoordinateLocation) > 0
}

func (p Place) withInstanceOf() any { p.InstanceOf = "place"; return p }

func (p Place) withShortName() any { p.Aliases = p.Aliases.withShortName(); return p }
