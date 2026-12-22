package model

type Chapter struct {
	Aliases []string    `yaml:"aliases"`
	Text    ChapterText `validate:"-"   yaml:"-"`
}

type ChapterText struct {
	Source          string // as written
	Verses          []Verse
	CrossReferences []CrossReference
}

type Verse struct {
	Number int
	ID     string // such as "v1"
	Text   string
	Links  []Link
}

// Link is a link such as [[genesis-12#^v1|Genesis 12:1]].
type Link struct {
	Note  string // "genesis-12"
	Verse string // "v1"
	Text  string // "Genesis 12:1"
	Embed bool   // written ![[...]]
}

// CrossReference is a link such as "- Verse 1: [[acts-2#^v6|Acts 2:6]] (24)".
type CrossReference struct {
	Verse int
	Link  Link
	Score *int // nil if it has none
}

type ChapterSchema struct {
	Head `yaml:",inline"`

	Properties ChapterProperties `yaml:"properties"`
}

type ChapterProperties struct {
	Aliases Property `validate:"required" yaml:"aliases"`
}
