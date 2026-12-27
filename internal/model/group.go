package model

type Group struct {
	Aliases       Aliases  `yaml:"aliases,omitempty"`
	InstanceOf    string   `yaml:"instance_of,omitempty"`
	PartOf        Link     `yaml:"part_of,omitempty"`
	Sources       []string `yaml:"sources,omitempty"`
	Certainty     string   `yaml:"certainty,omitempty"`
	Wikidata      string   `yaml:"wikidata,omitempty"`
	TheographicID []string `yaml:"theographic_id,omitempty"`
	TIPNRID       string   `yaml:"tipnr_id,omitempty"`
}

func (g Group) withInstanceOf() any { g.InstanceOf = "group"; return g }

func (g Group) withShortName() any { g.Aliases = g.Aliases.withShortName(); return g }
