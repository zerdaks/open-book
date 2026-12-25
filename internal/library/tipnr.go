package library

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

// TIPNREntity is one person, place or other named thing in TIPNR.
type TIPNREntity struct {
	// ID is TIPNR's unique name, such as "Abraham@Gen.11.26-1Pe".
	ID string
	// Kind is the section the entity is listed in: "person", "place",
	// "place+person", "other" or "excluded other".
	Kind string
	// Description is TIPNR's short description, such as "Man living at the
	// time of the Patriarchs".
	Description string
	// Fathers and Mothers hold the parents, of a person or of a place that
	// is also a person; Partners, Siblings and Offspring hold a person's
	// other relations.
	Fathers, Mothers, Siblings, Partners, Offspring []Relation
	// Forms lists each form of the name, with every verse that uses it.
	Forms []TIPNRForm
	// Briefest is TIPNR's briefest description, such as "Son of Terah".
	Briefest string
	// Tribe is a person's tribe or nation, through the father, such as
	// "Tribe of Levi" or "Early Patriarch".
	Tribe string
}

// Relation is a link from one TIPNR entity to another.
type Relation struct {
	// ID is the other entity's unique name.
	ID string
	// Marks holds TIPNR's marks on the link, such as "a" when the parent is
	// an ancestor rather than the actual parent, "d" when a group descended
	// from them, "f" for a founder, and "?" for an uncertain decision, or two
	// of them, such as "d?".
	Marks string
}

// TIPNRForm is one form of a name, such as "Abram" for Abraham.
type TIPNRForm struct {
	// Significance is TIPNR's kind of form, such as "Named" or "Greek".
	Significance string
	// Name is the form as the ESV writes it, such as "Abram", or the first
	// form TIPNR lists if the ESV has none.
	Name string
	// OtherNames lists TIPNR's other spellings of the form, such as "Didymus"
	// where the ESV has "Twin".
	OtherNames []string
	// Mentions lists every verse that uses this form.
	Mentions []Mention
}

// Mention is one use of a name in a verse.
type Mention struct {
	Ref Ref
	// Occurrence says which use of the name in the verse is meant, 1 for the
	// first and 2 for the second, or 0 when the name is used once.
	Occurrence int
}

var relationMarks = regexp.MustCompile(`\(([adf]\??|\?)\)`)

var (
	errRelation = errors.New("not a relation")
	errForm     = errors.New("not a form of a name")
)

// ReadTIPNR reads TIPNR's text file. Records are separated by lines starting
// with "$"; each has a header line of tab-separated fields, then a line per
// form of the name starting with "– ", then lines starting with "@". A
// reference, relation or form that cannot be read is an error.
func ReadTIPNR(r io.Reader) ([]TIPNREntity, error) {
	var (
		entities []TIPNREntity
		current  *TIPNREntity
		kind     string
		atHeader bool
	)

	flush := func() {
		if current != nil {
			entities = append(entities, *current)
			current = nil
		}
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	for line := 1; scanner.Scan(); line++ {
		var err error

		fields := strings.Split(strings.TrimRight(scanner.Text(), "\r"), "\t")
		first := strings.TrimSpace(fields[0])

		switch {
		case strings.HasPrefix(first, "$"):
			flush()

			kind = sectionKind(first)
			atHeader = true
		case atHeader && strings.Contains(first, "@"):
			current, err = tipnrHeader(fields, kind)
			atHeader = false
		case current == nil:
			atHeader = atHeader && first == ""
		case strings.HasPrefix(first, "– ") && first != "– Total":
			err = current.addForm(fields)
		case strings.HasPrefix(first, "@Briefest="):
			current.Briefest = strings.TrimSpace(strings.TrimPrefix(first, "@Briefest="))
		}

		if err != nil {
			return nil, fmt.Errorf("tipnr.txt line %d: %w", line, err)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("tipnr: %w", err)
	}

	flush()

	return entities, nil
}

// sectionKind reads the kind from a record separator such as
// "$========== PERSON(s)".
func sectionKind(separator string) string {
	kind := strings.TrimSpace(strings.TrimLeft(separator, "$="))
	kind = strings.TrimSuffix(kind, "(s)")

	return strings.ToLower(kind)
}

// tipnrHeader reads a record's header line. For people, its fields are:
// unique name and Strong number, description, parents (male + female),
// siblings, partners, offspring, and more.
func tipnrHeader(fields []string, kind string) (*TIPNREntity, error) {
	// field returns one field, or "" for a missing one or TIPNR's ">", which
	// marks an empty cell.
	field := func(i int) string {
		if i < len(fields) && strings.TrimSpace(fields[i]) != ">" {
			return strings.TrimSpace(fields[i])
		}

		return ""
	}

	id, _, _ := strings.Cut(field(0), "=")
	e := &TIPNREntity{ID: id, Kind: kind, Description: field(1)}

	var err error

	read := func(list string) []Relation {
		result, listErr := relations(list)
		err = errors.Join(err, listErr)

		return result
	}

	if kind == "person" || kind == "place+person" {
		fathers, mothers, _ := strings.Cut(field(2), "+")
		e.Fathers = read(fathers)
		e.Mothers = read(mothers)
	}

	// A place that is also a person has only parents; its other fields are
	// a place's, such as links to maps.
	if kind == "person" {
		e.Siblings = read(field(3))
		e.Partners = read(field(4))
		e.Offspring = read(field(5))
		e.Tribe = field(6)
	}

	return e, err
}

// relations reads a comma-separated list of unique names, each perhaps
// followed by marks such as "(a)".
func relations(s string) ([]Relation, error) {
	var result []Relation

	for item := range strings.SplitSeq(s, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		var marks strings.Builder
		for _, m := range relationMarks.FindAllStringSubmatch(item, -1) {
			marks.WriteString(m[1])
		}

		id := strings.TrimSpace(relationMarks.ReplaceAllString(item, ""))
		if !strings.Contains(id, "@") || strings.ContainsAny(id, "()") {
			return nil, fmt.Errorf("%w: %q", errRelation, item)
		}

		result = append(result, Relation{ID: id, Marks: marks.String()})
	}

	return result, nil
}

// addForm reads a form line: significance, unique name, Strong numbers, the
// name as translated, then every reference.
func (e *TIPNREntity) addForm(fields []string) error {
	if len(fields) < 5 {
		return fmt.Errorf("%w: %q", errForm, strings.Join(fields, " "))
	}

	found, err := mentions(fields[4])
	if err != nil {
		return err
	}

	name, others := formNames(fields[3])

	e.Forms = append(e.Forms, TIPNRForm{
		Significance: strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(fields[0]), "– ")),
		Name:         name,
		OtherNames:   others,
		Mentions:     found,
	})

	return nil
}

// mentions reads a list of references separated by semicolons. A few are
// joined by commas instead, and may then leave out the book and chapter they
// share with the one before, such as "Num.13.8,16".
func mentions(s string) ([]Mention, error) {
	var result []Mention

	for group := range strings.SplitSeq(s, ";") {
		chapter := "" // of the reference before, such as "Num.13."

		for ref := range strings.SplitSeq(group, ",") {
			ref = strings.TrimSpace(ref)

			// The Septuagint's verses are not the Berean Standard Bible's, and
			// "etc" ends a list TIPNR cut short.
			if ref == "" || ref == "etc" || strings.HasPrefix(ref, "LXX.") {
				continue
			}

			if !strings.Contains(ref, ".") {
				ref = chapter + ref
			}

			parsed, occurrence, err := parseTIPNR(ref)
			if err != nil {
				return nil, err
			}

			result = append(result, Mention{Ref: parsed, Occurrence: occurrence})
			chapter = ref[:strings.LastIndexByte(ref, '.')+1]
		}
	}

	return result, nil
}

// formNames reads the ESV's form from a translated name such as
// "Didymus =NIV,KJV; Twin =ESV", or the first form if the ESV has none, which
// TIPNR writes as "[ ]". It returns that form, then the others.
func formNames(s string) (string, []string) {
	var (
		names []string
		esv   string
	)

	for form := range strings.SplitSeq(s, ";") {
		name, versions, _ := strings.Cut(form, "=")

		name = strings.TrimSpace(name)
		if name == "" || strings.HasPrefix(name, "[") {
			continue
		}

		if esv == "" && strings.Contains(versions, "ESV") {
			esv = name
		}

		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	if esv == "" && len(names) > 0 {
		esv = names[0]
	}

	return esv, slices.DeleteFunc(names, func(name string) bool { return name == esv })
}
