package model

type Work struct {
	Aliases    Aliases  `yaml:"aliases,omitempty"`
	InstanceOf string   `yaml:"instance_of,omitempty"`
	Author     string   `yaml:"author,omitempty"`
	Tags       []string `yaml:"tags,omitempty"`
	Sources    []string `yaml:"sources,omitempty"`
	Wikidata   string   `yaml:"wikidata,omitempty"`
}
