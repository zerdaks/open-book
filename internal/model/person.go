package model

type Person struct {
	Aliases       Aliases  `yaml:"aliases"`
	InstanceOf    string   `yaml:"instance_of"`
	Father        Link     `yaml:"father"`
	Mother        Link     `validate:"omitempty,nefield=Father"                                 yaml:"mother"`
	Spouse        []Link   `yaml:"spouse"`
	Sibling       []Link   `yaml:"sibling"`
	DateOfBirth   Year     `yaml:"date_of_birth"`
	DateOfDeath   Year     `validate:"omitempty,gtefield=DateOfBirth|excluded_with=DateOfBirth" yaml:"date_of_death"`
	PlaceOfBirth  Link     `yaml:"place_of_birth"`
	PlaceOfDeath  Link     `yaml:"place_of_death"`
	MemberOf      []Link   `yaml:"member_of"`
	VerseCount    int      `yaml:"verse_count"`
	Chronology    string   `yaml:"chronology"`
	Sources       []string `yaml:"sources"`
	Certainty     string   `yaml:"certainty"`
	Wikidata      string   `yaml:"wikidata"`
	TheographicID []string `yaml:"theographic_id"`
	TIPNRID       string   `yaml:"tipnr_id"`
}

type PersonSchema struct {
	Head `yaml:",inline"`

	DependentRequired PersonDependentRequired `yaml:"dependentRequired"`
	DependentSchemas  PersonDependentSchemas  `yaml:"dependentSchemas"`
	Properties        PersonProperties        `yaml:"properties"`
}

type PersonDependentRequired struct {
	DateOfBirth []string `validate:"required,min=1,dive,oneof=chronology" yaml:"date_of_birth"`
	DateOfDeath []string `validate:"required,min=1,dive,oneof=chronology" yaml:"date_of_death"`
}

type PersonDependentSchemas struct {
	Chronology Condition `validate:"required" yaml:"chronology"`
}

type PersonProperties struct {
	Aliases       Property `validate:"required" yaml:"aliases"`
	InstanceOf    Property `validate:"required" yaml:"instance_of"`
	Father        Property `validate:"required" yaml:"father"`
	Mother        Property `validate:"required" yaml:"mother"`
	Spouse        Property `validate:"required" yaml:"spouse"`
	Sibling       Property `validate:"required" yaml:"sibling"`
	DateOfBirth   Property `validate:"required" yaml:"date_of_birth"`
	DateOfDeath   Property `validate:"required" yaml:"date_of_death"`
	PlaceOfBirth  Property `validate:"required" yaml:"place_of_birth"`
	PlaceOfDeath  Property `validate:"required" yaml:"place_of_death"`
	MemberOf      Property `validate:"required" yaml:"member_of"`
	VerseCount    Property `validate:"required" yaml:"verse_count"`
	Chronology    Property `validate:"required" yaml:"chronology"`
	Sources       Property `validate:"required" yaml:"sources"`
	Certainty     Property `validate:"required" yaml:"certainty"`
	Wikidata      Property `validate:"required" yaml:"wikidata"`
	TheographicID Property `validate:"required" yaml:"theographic_id"`
	TIPNRID       Property `validate:"required" yaml:"tipnr_id"`
}
