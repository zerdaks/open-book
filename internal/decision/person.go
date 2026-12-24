package decision

type Person struct {
	TheographicID OneOrMore    `yaml:"theographic_id"`
	TIPNRID       string       `yaml:"tipnr_id"`
	Wikidata      string       `yaml:"wikidata"`
	Certainty     string       `yaml:"certainty"`
	Choose        PersonChoice `yaml:"choose"`
}

// PersonChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PersonChoice struct {
	Father       []string `yaml:"father"`
	Mother       []string `yaml:"mother"`
	Spouse       []string `yaml:"spouse"`
	Sibling      []string `yaml:"sibling"`
	DateOfBirth  []string `yaml:"date_of_birth"`
	DateOfDeath  []string `yaml:"date_of_death"`
	PlaceOfBirth []string `yaml:"place_of_birth"`
	PlaceOfDeath []string `yaml:"place_of_death"`
	MemberOf     []string `yaml:"member_of"`
}
