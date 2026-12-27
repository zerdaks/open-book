package decision

type Person struct {
	TheographicID OneOrMore    `json:"theographic_id,omitzero" yaml:"theographic_id"`
	TIPNRID       string       `json:"tipnr_id,omitzero"       yaml:"tipnr_id"`
	Wikidata      string       `json:"wikidata,omitzero"       yaml:"wikidata"`
	Certainty     string       `json:"certainty,omitzero"      yaml:"certainty"`
	Choose        PersonChoice `json:"choose,omitzero"         yaml:"choose"`
}

// PersonChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type PersonChoice struct {
	Father       []string `json:"father,omitzero"         yaml:"father"`
	Mother       []string `json:"mother,omitzero"         yaml:"mother"`
	Spouse       []string `json:"spouse,omitzero"         yaml:"spouse"`
	Sibling      []string `json:"sibling,omitzero"        yaml:"sibling"`
	DateOfBirth  []string `json:"date_of_birth,omitzero"  yaml:"date_of_birth"`
	DateOfDeath  []string `json:"date_of_death,omitzero"  yaml:"date_of_death"`
	PlaceOfBirth []string `json:"place_of_birth,omitzero" yaml:"place_of_birth"`
	PlaceOfDeath []string `json:"place_of_death,omitzero" yaml:"place_of_death"`
	MemberOf     []string `json:"member_of,omitzero"      yaml:"member_of"`
}
