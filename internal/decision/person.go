package decision

type Person struct {
	TheographicID OneOrMore `json:"theographic_id,omitzero" yaml:"theographic_id"`
	TIPNRID       string    `json:"tipnr_id,omitzero"       yaml:"tipnr_id"`
	Wikidata      string    `json:"wikidata,omitzero"       yaml:"wikidata"`
	Certainty     string    `json:"certainty,omitzero"      yaml:"certainty"`
	Father        string    `json:"father,omitzero"         yaml:"father"` // "[[terah-son-of-nahor]]"
	Mother        string    `json:"mother,omitzero"         yaml:"mother"`
	Spouse        []string  `json:"spouse,omitzero"         yaml:"spouse"` // "[[sarah]]"
	Sibling       []string  `json:"sibling,omitzero"        yaml:"sibling"`
	PlaceOfBirth  string    `json:"place_of_birth,omitzero" yaml:"place_of_birth"` // "[[ur-city]]"
	PlaceOfDeath  string    `json:"place_of_death,omitzero" yaml:"place_of_death"`
	MemberOf      []string  `json:"member_of,omitzero"      yaml:"member_of"` // "[[nation-of-israel]]"
	Uncertain     []string  `json:"uncertain,omitzero"      yaml:"uncertain"` // links in the fields above that may be wrong
	LeaveOut      []string  `json:"leave_out,omitzero"      yaml:"leave_out"`
}
