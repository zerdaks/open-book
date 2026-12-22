package model

type Chapter struct {
	Aliases []string `yaml:"aliases"`
}

type ChapterSchema struct {
	Head `yaml:",inline"`

	Properties ChapterProperties `yaml:"properties"`
}

type ChapterProperties struct {
	Aliases Property `validate:"required" yaml:"aliases"`
}
