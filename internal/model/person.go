package model

type Person struct {
	Aliases       Aliases  `yaml:"aliases,omitempty"`
	InstanceOf    string   `yaml:"instance_of,omitempty"`
	Father        Link     `yaml:"father,omitempty"`
	Mother        Link     `validate:"omitempty,nefield=Father"                                 yaml:"mother,omitempty"`
	Spouse        []Link   `yaml:"spouse,omitempty"`
	Sibling       []Link   `yaml:"sibling,omitempty"`
	DateOfBirth   Year     `yaml:"date_of_birth,omitempty"`
	DateOfDeath   Year     `validate:"omitempty,gtefield=DateOfBirth|excluded_with=DateOfBirth" yaml:"date_of_death,omitempty"`
	PlaceOfBirth  Link     `yaml:"place_of_birth,omitempty"`
	PlaceOfDeath  Link     `yaml:"place_of_death,omitempty"`
	MemberOf      []Link   `yaml:"member_of,omitempty"`
	VerseCount    int      `yaml:"verse_count,omitempty"`
	Chronology    string   `yaml:"chronology,omitempty"`
	Sources       []string `yaml:"sources,omitempty"`
	Certainty     string   `yaml:"certainty,omitempty"`
	Uncertain     []Link   `yaml:"uncertain,omitempty"`
	Wikidata      string   `yaml:"wikidata,omitempty"`
	TheographicID []string `yaml:"theographic_id,omitempty"`
	TIPNRID       string   `yaml:"tipnr_id,omitempty"`
}

// IsUncertain says if the link is one of those that may be wrong.
func (p Person) IsUncertain(link Link) bool {
	for _, uncertain := range p.Uncertain {
		if uncertain.Note == link.Note {
			return true
		}
	}

	return false
}

func (p Person) withInstanceOf() any { p.InstanceOf = "person"; return p }

func (p Person) withShortName() any { p.Aliases = p.Aliases.withShortName(); return p }

func (p Person) withChronology() any {
	if p.DateOfBirth != 0 || p.DateOfDeath != 0 {
		p.Chronology = "traditional"
	}

	return p
}
