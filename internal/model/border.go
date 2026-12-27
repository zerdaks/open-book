package model

import "strings"

type Border struct {
	Aliases      Aliases  `yaml:"aliases,omitempty"`
	InstanceOf   string   `yaml:"instance_of,omitempty"`
	Verses       []Link   `yaml:"verses,omitempty"`
	BorderOf     Link     `yaml:"border_of,omitempty"`
	BorderPlaces []Link   `yaml:"border_places,omitempty"`
	Style        int      `yaml:"style,omitempty"`
	Sources      []string `yaml:"sources,omitempty"`
}

// Reference returns the border's verses as text, such as "Genesis 10:19–20".
func (b Border) Reference() string {
	verses := make([]string, 0, len(b.Verses))
	for _, verse := range b.Verses {
		verses = append(verses, verse.Text)
	}

	return strings.Join(verses, ", ")
}

func (b Border) withInstanceOf() any { b.InstanceOf = "border"; return b }
