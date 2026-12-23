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
