package model

type Claim struct {
	Aliases                       Aliases  `yaml:"aliases,omitempty"`
	InstanceOf                    string   `yaml:"instance_of,omitempty"`
	StatedIn                      Link     `yaml:"stated_in,omitempty"`
	SectionVerseParagraphOrClause string   `yaml:"section_verse_paragraph_or_clause,omitempty"`
	MainSubject                   []Link   `yaml:"main_subject,omitempty"`
	Explanation                   string   `yaml:"explanation,omitempty"`
	DescribedAtURL                []string `yaml:"described_at_url,omitempty"`
	Text                          string   `yaml:"-"`
}
