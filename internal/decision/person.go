package decision

type Person struct {
	TheographicID OneOrMore    `validate:"unique" yaml:"theographic_id"`
	TIPNRID       string       `yaml:"tipnr_id"`
	Wikidata      string       `yaml:"wikidata"`
	Certainty     string       `yaml:"certainty"`
	Choose        PersonChoice `yaml:"choose"`
}

// PersonChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PersonChoice struct {
	Father       []string `validate:"max=1"  yaml:"father"`
	Mother       []string `validate:"max=1"  yaml:"mother"`
	Spouse       []string `validate:"unique" yaml:"spouse"`
	Sibling      []string `validate:"unique" yaml:"sibling"`
	DateOfBirth  []string `validate:"max=0"  yaml:"date_of_birth"`
	DateOfDeath  []string `validate:"max=0"  yaml:"date_of_death"`
	PlaceOfBirth []string `validate:"max=1"  yaml:"place_of_birth"`
	PlaceOfDeath []string `validate:"max=1"  yaml:"place_of_death"`
	MemberOf     []string `validate:"unique" yaml:"member_of"`
}
