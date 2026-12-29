// Package brief holds what the sources say about one chapter, and writes it as YAML.
package brief

import "github.com/zerdaks/open-book/internal/source"

// Brief is what the sources say about one chapter: its verses, then the entry of
// everyone and everything they name, by ID.
type Brief struct {
	Chapter     string                `yaml:"chapter"` // "Genesis 11"
	Verses      []Verse               `yaml:"verses"`
	Theographic Theographic           `yaml:"theographic"`
	TIPNR       map[string]TIPNREntry `yaml:"tipnr"`
	OpenBible   OpenBible             `yaml:"openbible"`
	Names       map[string]string     `yaml:"names"` // "Terah", by each Theographic ID in the brief
}

type Theographic struct {
	People map[string]source.TheographicPerson `yaml:"people"`
	Places map[string]source.TheographicPlace  `yaml:"places"`
	Groups map[string]source.TheographicGroup  `yaml:"groups"`
	Events map[string]source.TheographicEvent  `yaml:"events"` // their verses are links
}

type TIPNREntry struct {
	source.TIPNREntry `yaml:",inline"`

	SharesNameWith []Namesake `yaml:"shares_name_with,omitempty"`
}

// Namesake is another TIPNR entry with the same name, whatever its kind: the
// place "Haran@Gen.11.31-Act" for the person "Haran@Gen.11.26-".
type Namesake struct {
	ID          string `yaml:"id"`
	Description string `yaml:"description,omitempty"` // a place has none, so its OpenBibleName
}

type OpenBible struct {
	AncientPlaces map[string]source.AncientPlace `yaml:"ancient_places"`
	ModernPlaces  map[string]source.ModernPlace  `yaml:"modern_places"`
}

// Verse gives the IDs of the entries that the sources name in it.
type Verse struct {
	Number        string         `yaml:"number"`
	Text          string         `yaml:"text"` // empty if the BSB leaves the verse out
	Names         Names          `yaml:"names,omitempty"`
	Places        Places         `yaml:"places,omitempty"`
	Events        []string       `yaml:"events,omitempty"`         // Theographic's
	RelatedVerses []RelatedVerse `yaml:"related_verses,omitempty"` // the highest score first
}

// RelatedVerse is a verse, or a range of them, that a cross-reference points to.
type RelatedVerse struct {
	Link  string `yaml:"link"`  // "[[isaiah-41#^v6|Isaiah 41:6–7]]"
	Score int    `yaml:"score"` // how relevant readers find it; can be negative
}

type Names struct {
	TIPNR       []TIPNRName `yaml:"tipnr,omitempty"`       // places too
	Theographic []string    `yaml:"theographic,omitempty"` // people and groups
}

// TIPNRName is one use of a name in a verse.
type TIPNRName struct {
	ID         string             `yaml:"id"`
	Names      []source.TIPNRName `yaml:"names"`                // as the translations spell it here
	Occurrence string             `yaml:"occurrence,omitempty"` // "b" for its second use in the verse, or empty if TIPNR gives no letter
}

type Places struct {
	Theographic []string `yaml:"theographic,omitempty"`
	OpenBible   []string `yaml:"openbible,omitempty"` // ancient places
}
