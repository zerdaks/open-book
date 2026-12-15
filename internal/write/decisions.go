package write

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/vault"
)

// file is one chapter's decisions file, agent/decisions/<book>-<chapter>.yaml:
//
//	people:
//	  Abraham:                          # the note's readable name
//	    theographic: reccdFYIq50NyxNej  # the entity's ID in each source, or a list
//	                                    # if Theographic has several records of it
//	    tipnr: Abraham@Gen.11.26-1Pe
//	    wikidata: Q9181
//	places:
//	  Haran (city):
//	    tipnr: Haran@Gen.11.31-Act
//	    openbible: a6d9af3
//	    site: mc9a69d                   # which candidate site, if there are several
//	    certainty: probable
//	    choose:                         # which of the sources' values to write
//	      located_in: [Paddan-aram]     # or [] to leave the property out
//	verses:
//	  4:                                # each name to link, in the verse's order
//	    - Abram: Abraham
//	    - Haran: Haran (city)
//	    - Israel: ~                     # left as plain text
//	skip:
//	  reccZB8SVU5bEMcgo: everywhere     # never named: God
//	  recOdl9oB4UWmbiqP: [15]           # not named in this chapter's verse 15
//
// groups, events and periods are written like people and places. A group
// listed in TIPNR only as a person's tribe has that tribe as its tipnr, such
// as "Tribe of Levi". An entity is decided in one file, whichever chapter
// that is for, and every other file refers to it by its readable name.
type file struct {
	People  map[string]entityDecision    `yaml:"people"`
	Places  map[string]entityDecision    `yaml:"places"`
	Groups  map[string]entityDecision    `yaml:"groups"`
	Events  map[string]entityDecision    `yaml:"events"`
	Periods map[string]entityDecision    `yaml:"periods"`
	Verses  map[int][]map[string]*string `yaml:"verses"`
	Skip    map[string]skipped           `yaml:"skip"`
}

// entityDecision says which record of each source describes an entity, and
// settles what the sources leave open.
type entityDecision struct {
	Theographic recordIDs           `yaml:"theographic"`
	TIPNR       string              `yaml:"tipnr"`
	OpenBible   string              `yaml:"openbible"`
	Wikidata    string              `yaml:"wikidata"`
	Site        string              `yaml:"site"`
	Certainty   string              `yaml:"certainty"`
	Choose      map[string][]string `yaml:"choose"`
}

// recordIDs lists the records a source has of one entity, its main record
// first: Theographic has one for Babylon and another for Babel.
type recordIDs []string

// UnmarshalYAML reads one ID or a list of them.
func (r *recordIDs) UnmarshalYAML(node *yaml.Node) error {
	ids := []string{node.Value}

	if node.Kind != yaml.ScalarNode {
		if err := node.Decode(&ids); err != nil {
			return fmt.Errorf("line %d: %w", node.Line, err)
		}
	}

	*r = appendNew(nil, ids...)

	return nil
}

// skipped says where a source's ID is not followed: everywhere, or in some of
// the chapter's verses.
type skipped struct {
	everywhere bool
	verses     []int
}

var errSkip = errors.New(`skip takes "everywhere" or a list of verses`)

// UnmarshalYAML reads "everywhere" or a list of verse numbers.
func (s *skipped) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Value == "everywhere" {
		s.everywhere = true

		return nil
	}

	if err := node.Decode(&s.verses); err != nil || len(s.verses) == 0 {
		return fmt.Errorf("line %d: %w", node.Line, errSkip)
	}

	return nil
}

// noteType is one of the annotation note types, as instance_of names it.
type noteType string

const (
	person noteType = "person"
	place  noteType = "place"
	group  noteType = "group"
	event  noteType = "event"
	period noteType = "period"
)

// folders maps each annotation note type to its folder in the vault.
var folders = map[noteType]string{
	person: "people", place: "places", group: "groups", event: "events", period: "periods",
}

// entity is one person, place, group, event or period the decisions name.
type entity struct {
	entityDecision

	kind noteType
	// name is the note's readable name, such as "Haran (city)", and slug the
	// note's name, such as "haran-city".
	name, slug string
	// chapter is the chapter whose file decides the entity.
	chapter string
	// texts lists the words linked to the entity in any chapter.
	texts []string
}

func (e *entity) path() string {
	return folders[e.kind] + "/" + e.slug + ".md"
}

// ids lists the entity's ID in every record of every source.
func (e *entity) ids() []string {
	return slices.DeleteFunc(slices.Concat(e.Theographic, []string{e.TIPNR, e.OpenBible}),
		func(id string) bool { return id == "" })
}

// link is one decision on a word of a verse: the entity it links to, or nil
// if it stays plain text.
type link struct {
	text   string
	entity *entity
}

// Decisions holds every chapter's decisions. An entity is written from all of
// them, so its note comes out the same whichever chapter writes it.
type Decisions struct {
	// entities is sorted by type, then name.
	entities []*entity
	byName   map[string]*entity
	// verses and skips hold each chapter's links and skipped IDs by verse.
	verses map[string]map[int][]link
	skips  map[string]map[string][]int
	// everywhere holds the IDs skipped in every chapter, and the chapter whose
	// file skips each.
	everywhere map[string]string
}

var (
	errDecision = errors.New("decision")
	wikidataID  = regexp.MustCompile(`^Q[1-9][0-9]*$`)
)

// ReadDecisions reads every chapter's decisions file in fsys, the
// agent/decisions folder.
func ReadDecisions(fsys fs.FS) (*Decisions, error) {
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, fmt.Errorf("decisions: %w", err)
	}

	d := &Decisions{
		byName:     map[string]*entity{},
		verses:     map[string]map[int][]link{},
		skips:      map[string]map[string][]int{},
		everywhere: map[string]string{},
	}

	files := make(map[string]file, len(names))

	for _, name := range names {
		slug := strings.TrimSuffix(path.Base(name), ".yaml")

		if _, _, err := brief.ParseChapter(slug); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		f, err := readFile(fsys, name)
		if err != nil {
			return nil, err
		}

		files[slug] = f

		if err := d.addEntities(slug, f); err != nil {
			return nil, err
		}
	}

	// Verses refer to entities of any file, so they are read last.
	for _, slug := range sortedKeys(files) {
		if err := d.addVerses(slug, files[slug]); err != nil {
			return nil, err
		}
	}

	slices.SortFunc(d.entities, func(x, y *entity) int { return strings.Compare(x.path(), y.path()) })

	return d, d.checkEntities()
}

func readFile(fsys fs.FS, name string) (file, error) {
	var f file

	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return f, fmt.Errorf("decisions: %w", err)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	// A chapter that names nobody needs no decisions, so its file may be empty.
	if err := decoder.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return f, fmt.Errorf("%s: %w", name, err)
	}

	return f, nil
}

func (d *Decisions) addEntities(chapter string, f file) error {
	for _, section := range []struct {
		kind     noteType
		entities map[string]entityDecision
	}{{person, f.People}, {place, f.Places}, {group, f.Groups}, {event, f.Events}, {period, f.Periods}} {
		for _, name := range sortedKeys(section.entities) {
			if other := d.byName[name]; other != nil {
				return fmt.Errorf("%w: %s: %q is already decided in %s: decide it in one file",
					errDecision, chapter, name, other.chapter)
			}

			e := &entity{
				entityDecision: section.entities[name],
				kind:           section.kind, name: name, slug: vault.Slug(name), chapter: chapter,
			}
			d.byName[name] = e
			d.entities = append(d.entities, e)
		}
	}

	for _, id := range sortedKeys(f.Skip) {
		if f.Skip[id].everywhere {
			d.everywhere[id] = chapter

			continue
		}

		if d.skips[chapter] == nil {
			d.skips[chapter] = map[string][]int{}
		}

		d.skips[chapter][id] = f.Skip[id].verses
	}

	return nil
}

func (d *Decisions) addVerses(chapter string, f file) error {
	d.verses[chapter] = make(map[int][]link, len(f.Verses))

	for _, number := range sortedKeys(f.Verses) {
		for _, item := range f.Verses[number] {
			if len(item) != 1 {
				return fmt.Errorf("%w: %s: verse %d: write one name per list item, such as \"- Abram: Abraham\"",
					errDecision, chapter, number)
			}

			for text, name := range item {
				l := link{text: text}

				if strings.TrimSpace(text) == "" {
					return fmt.Errorf("%w: %s: verse %d: a link has no text", errDecision, chapter, number)
				}

				if name != nil {
					if l.entity = d.byName[*name]; l.entity == nil {
						return fmt.Errorf("%w: %s: verse %d: %q links to %q, which no decision names",
							errDecision, chapter, number, text, *name)
					}

					l.entity.texts = appendNew(l.entity.texts, text)
				}

				d.verses[chapter][number] = append(d.verses[chapter][number], l)
			}
		}
	}

	return nil
}

// checkEntities reports the first entity whose decisions cannot be right on
// their own, whatever the sources say.
func (d *Decisions) checkEntities() error {
	slugs := map[string]*entity{}
	ids := map[string]*entity{}
	qualified := map[string]*entity{} // by the slug of the name they share

	for _, e := range d.entities {
		if bare, _, ok := strings.Cut(e.name, " ("); ok {
			qualified[vault.Slug(bare)] = e
		}
	}

	for _, e := range d.entities {
		fail := func(format string, args ...any) error {
			return fmt.Errorf("%w: %s: %q %s", errDecision, e.chapter, e.name, fmt.Sprintf(format, args...))
		}

		if e.slug == "" {
			return fail("makes no note name")
		}

		if other := slugs[e.slug]; other != nil {
			return fail("and %q (%s) share the note name %q: qualify both", other.name, other.chapter, e.slug)
		}

		slugs[e.slug] = e

		if other := qualified[e.slug]; other != nil {
			return fail("shares its name with %q (%s): qualify both", other.name, other.chapter)
		}

		if len(e.Theographic) == 0 && e.TIPNR == "" {
			return fail("has no theographic or tipnr ID")
		}

		if e.kind != place && (e.OpenBible != "" || e.Site != "") {
			return fail("is a %s: only a place has openbible and site", e.kind)
		}

		if e.Site != "" && e.OpenBible == "" {
			return fail("has a site but no openbible")
		}

		if (e.kind == event || e.kind == period) && e.TIPNR != "" {
			return fail("is a %s, which TIPNR does not list", e.kind)
		}

		if e.Certainty != "" && e.Certainty != "probable" && e.Certainty != "possible" {
			return fail("has certainty %q: use probable or possible, or leave it out when certain", e.Certainty)
		}

		if e.Wikidata != "" && !wikidataID.MatchString(e.Wikidata) {
			return fail("has wikidata %q, which is not an item ID such as Q9181", e.Wikidata)
		}

		for _, id := range e.ids() {
			if d.everywhere[id] != "" {
				return fail("has the ID %s, which is also skipped everywhere", id)
			}

			// TIPNR lists some names as both a place and a person, or a place
			// and its people, under one ID.
			key := string(e.kind) + " " + id
			if e.kind == period {
				key = string(event) + " " + id // both come from the same table
			}

			if other := ids[key]; other != nil {
				return fail("and %q (%s) are the same entity: both have the ID %s", other.name, other.chapter, id)
			}

			ids[key] = e
		}
	}

	return nil
}

// find returns the entity of one of the kinds with a source's ID, or nil.
func (d *Decisions) find(id string, kinds ...noteType) *entity {
	for _, e := range d.entities {
		if slices.Contains(kinds, e.kind) && (slices.Contains(e.Theographic, id) || e.TIPNR == id) {
			return e
		}
	}

	return nil
}

// sortedKeys returns a map's keys in order, so that every run is alike.
func sortedKeys[K int | string, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	return keys
}

// appendNew appends each value the list does not hold yet.
func appendNew[T comparable](list []T, values ...T) []T {
	for _, v := range values {
		if !slices.Contains(list, v) {
			list = append(list, v)
		}
	}

	return list
}
