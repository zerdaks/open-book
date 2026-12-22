package model

import "github.com/santhosh-tekuri/jsonschema/v6"

type CommonSchema struct {
	Schema string `yaml:"$schema"`
	Defs   Defs   `yaml:"$defs"`
}

type Defs struct {
	Item            ValueType `validate:"required" yaml:"item"`
	Items           ValueType `validate:"required" yaml:"items"`
	Verse           ValueType `validate:"required" yaml:"verse"`
	Verses          ValueType `validate:"required" yaml:"verses"`
	Outline         ValueType `validate:"required" yaml:"outline"`
	Time            ValueType `validate:"required" yaml:"time"`
	GlobeCoordinate ValueType `validate:"required" yaml:"globe-coordinate"`
	String          ValueType `validate:"required" yaml:"string"`
	Strings         ValueType `validate:"required" yaml:"strings"`
	PlaceType       ValueType `validate:"required" yaml:"place-type"`
	PlaceTypes      ValueType `validate:"required" yaml:"place-types"`
	Count           ValueType `validate:"required" yaml:"count"`
	Confidence      ValueType `validate:"required" yaml:"confidence"`
	Certainty       ValueType `validate:"required" yaml:"certainty"`
	Chronology      ValueType `validate:"required" yaml:"chronology"`
	TheographicID   ValueType `validate:"required" yaml:"theographic-id"`
	TheographicIDs  ValueType `validate:"required" yaml:"theographic-ids"`
	TIPNRID         ValueType `validate:"required" yaml:"tipnr-id"`
	ItemID          ValueType `validate:"required" yaml:"item-id"`
}

type ValueType struct {
	Description string   `yaml:"description"`
	Datatype    string   `validate:"omitempty,oneof=external-id globe-coordinate quantity string time wikibase-item" yaml:"x-datatype"`
	Gap         []string `yaml:"x-gap"`

	Ref     string      `yaml:"$ref"`
	Type    string      `yaml:"type"`
	Const   any         `yaml:"const"`
	Enum    []string    `yaml:"enum"`
	Pattern string      `yaml:"pattern"`
	AnyOf   []ValueType `yaml:"anyOf"`
	Not     *ValueType  `yaml:"not"`

	Items       *ValueType  `yaml:"items"`
	PrefixItems []ValueType `yaml:"prefixItems"`
	UniqueItems bool        `yaml:"uniqueItems"`

	// Limits are pointers, since 0 is a limit.
	MinItems  *int     `yaml:"minItems"`
	MaxItems  *int     `yaml:"maxItems"`
	MinLength *int     `yaml:"minLength"`
	Minimum   *float64 `yaml:"minimum"`
	Maximum   *float64 `yaml:"maximum"`
}

type Property struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Ref         string   `yaml:"$ref"`
	Const       string   `yaml:"const"`
	Wikidata    string   `validate:"omitempty,startswith=P" yaml:"x-wikidata"`
	Gap         []string `yaml:"x-gap"`
	// A map, since a name without a label would load as if missing.
	Derived map[string]string `yaml:"x-derived"`
}

type Head struct {
	Schema string `validate:"required" yaml:"$schema"`
	Type   string `validate:"required" yaml:"type"`
	// A pointer, since false must be given.
	AdditionalProperties *bool    `validate:"required,eq=false"                                                                          yaml:"additionalProperties"`
	Required             []string `validate:"required,min=1,dive,oneof=aliases border_of border_places instance_of sources style verses" yaml:"required"`

	compiled *jsonschema.Schema
}

// Condition is what a note must also meet when it has a property.
type Condition struct {
	Required   []string             `validate:"dive,oneof=coordinate_confidence coordinate_location date_of_birth date_of_death end_time point_in_time start_time" yaml:"required"`
	Properties *ConditionProperties `yaml:"properties"`
	AnyOf      []Condition          `validate:"dive"                                                                                                               yaml:"anyOf"`
	Not        *Condition           `yaml:"not"`
	If         *Condition           `yaml:"if"`
	Then       *Condition           `yaml:"then"`
}

type ConditionProperties struct {
	CoordinateLocation ValueType `yaml:"coordinate_location"`
}

// Events and periods share these.

type DatedDependentRequired struct {
	PointInTime []string `validate:"required,min=1,dive,oneof=chronology"            yaml:"point_in_time"`
	StartTime   []string `validate:"required,min=1,dive,oneof=chronology end_time"   yaml:"start_time"`
	EndTime     []string `validate:"required,min=1,dive,oneof=chronology start_time" yaml:"end_time"`
}

type DatedDependentSchemas struct {
	Chronology  Condition `validate:"required" yaml:"chronology"`
	PointInTime Condition `validate:"required" yaml:"point_in_time"`
}
