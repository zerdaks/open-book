package sources

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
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
	// Unread lists references TIPNR wrote that could not be read, such as a
	// reference to an unknown book.
	Unread []string
}

// Relation is a link from one TIPNR entity to another.
type Relation struct {
	// ID is the other entity's unique name.
	ID string
	// Marks holds TIPNR's marks on the link, such as "a" when the parent is
	// an ancestor rather than the actual parent, "d" when a group descended
	// from them, "f" for a founder, and "?" for an uncertain decision.
	Marks string
}

// TIPNRForm is one form of a name, such as "Abram" for Abraham.
type TIPNRForm struct {
	// Significance is TIPNR's kind of form, such as "Named" or "Greek".
	Significance string
	// Name is the form as the ESV writes it, such as "Abram".
	Name string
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

var relationMarks = regexp.MustCompile(`\(([adf?])\)`)

// ReadTIPNR reads TIPNR's text file. Records are separated by lines starting
// with "$"; each has a header line of tab-separated fields, then a line per
// form of the name starting with "– ", then lines starting with "@".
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

	for scanner.Scan() {
		fields := strings.Split(strings.TrimRight(scanner.Text(), "\r"), "\t")
		first := strings.TrimSpace(fields[0])

		switch {
		case strings.HasPrefix(first, "$"):
			flush()

			kind = sectionKind(first)
			atHeader = true
		case atHeader && strings.Contains(first, "@"):
			current = tipnrHeader(fields, kind)
			atHeader = false
		case current == nil:
			atHeader = atHeader && first == ""
		case strings.HasPrefix(first, "– ") && first != "– Total":
			current.addForm(fields)
		case strings.HasPrefix(first, "@Briefest="):
			current.Briefest = strings.TrimSpace(strings.TrimPrefix(first, "@Briefest="))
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
func tipnrHeader(fields []string, kind string) *TIPNREntity {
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

	if kind == "person" || kind == "place+person" {
		fathers, mothers, _ := strings.Cut(field(2), "+")
		e.Fathers = relations(fathers)
		e.Mothers = relations(mothers)
	}

	// A place that is also a person has only parents; its other fields are
	// a place's, such as links to maps.
	if kind == "person" {
		e.Siblings = relations(field(3))
		e.Partners = relations(field(4))
		e.Offspring = relations(field(5))
		e.Tribe = field(6)
	}

	return e
}

// relations reads a comma-separated list of unique names, each perhaps
// followed by marks such as "(a)".
func relations(s string) []Relation {
	var result []Relation

	for item := range strings.SplitSeq(s, ",") {
		item = strings.TrimSpace(item)
		if !strings.Contains(item, "@") {
			continue
		}

		var marks strings.Builder
		for _, m := range relationMarks.FindAllStringSubmatch(item, -1) {
			marks.WriteString(m[1])
		}

		id := strings.TrimSpace(relationMarks.ReplaceAllString(item, ""))
		result = append(result, Relation{ID: id, Marks: marks.String()})
	}

	return result
}

// addForm reads a form line: significance, unique name, Strong numbers, the
// name as translated, then every reference.
func (e *TIPNREntity) addForm(fields []string) {
	if len(fields) < 5 {
		return
	}

	form := TIPNRForm{
		Significance: strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(fields[0]), "– ")),
		Name:         esvName(fields[3]),
	}

	for ref := range strings.SplitSeq(fields[4], ";") {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}

		parsed, occurrence, err := parseTIPNR(ref)
		if err != nil {
			e.Unread = append(e.Unread, ref)

			continue
		}

		form.Mentions = append(form.Mentions, Mention{Ref: parsed, Occurrence: occurrence})
	}

	e.Forms = append(e.Forms, form)
}

// esvName reads the ESV's form from a translated name such as
// "Haran =ESV,KJV; Harran =NIV", or returns the name if it is plain.
func esvName(s string) string {
	first, _, _ := strings.Cut(s, ";")
	name, _, _ := strings.Cut(first, " =")

	return strings.TrimSpace(name)
}
