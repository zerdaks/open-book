package model

import "strings"

type Border struct {
	Aliases      Aliases  `yaml:"aliases"`
	InstanceOf   string   `yaml:"instance_of"`
	Verses       []Link   `yaml:"verses"`
	BorderOf     Link     `yaml:"border_of"`
	BorderPlaces []Link   `yaml:"border_places"`
	Style        int      `yaml:"style"`
	Sources      []string `yaml:"sources"`
}

// Reference returns the border's verses as text, such as "Genesis 10:19–20".
func (b Border) Reference() string {
	verses := make([]string, 0, len(b.Verses))
	for _, verse := range b.Verses {
		verses = append(verses, verse.Text)
	}

	return strings.Join(verses, ", ")
}
