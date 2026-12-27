package source

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var (
	errNoTIPNREntry  = errors.New("family link to an entry that is not in the file")
	errNameNotListed = errors.New("name with (, ) or / is not in inconsistencies.yaml")
)

// capitalized matches a name such as "(Mount )Seir".
var capitalized = regexp.MustCompile(`^\P{L}*\p{Lu}`)

// TIPNREntry is one person, place or other name in TIPNR.
type TIPNREntry struct {
	ID            string      `yaml:"id"`                       // "Aaron@Exo.4.14-Heb"
	Kind          string      `yaml:"kind,omitempty"`           // "PERSON(s)", "PLACE", "PLACE+PERSON", "OTHER" or "EXCLUDED OTHER"
	Description   string      `yaml:"description,omitempty"`    // "High Priest living at the time of Egypt and Wilderness"
	OpenBibleName string      `yaml:"openbible_name,omitempty"` // places only: "Abel-beth-maacah"
	Summary       string      `yaml:"summary,omitempty"`        // one sentence, with tags
	Briefest      string      `yaml:"briefest,omitempty"`       // "High Priest"
	Ambiguity     string      `yaml:"ambiguity,omitempty"`      // a link to TIPNR's notes on an unclear family link, or empty
	Tribe         string      `yaml:"tribe,omitempty"`          // people only: "Tribe of Levi"
	Fathers       []TIPNRLink `yaml:"fathers,omitempty"`
	Mothers       []TIPNRLink `yaml:"mothers,omitempty"`
	Siblings      []TIPNRLink `yaml:"siblings,omitempty"`
	Partners      []TIPNRLink `yaml:"partners,omitempty"`
	Offspring     []TIPNRLink `yaml:"offspring,omitempty"`
	Forms         []TIPNRForm `yaml:"forms,omitempty"`
}

// TIPNRLink is a link to a relative.
type TIPNRLink struct {
	ID   string `yaml:"id"`             // "Canaan@Gen.9.18-1Ch"
	Mark string `yaml:"mark,omitempty"` // "a" ancestor, "d" of a group, "f" founder, "?" uncertain
}

// TIPNRForm is one form of an entry's name.
type TIPNRForm struct {
	Significance string      `yaml:"significance,omitempty"` // "Named", "Greek"
	Names        []TIPNRName `yaml:"names,omitempty"`
	Verses       []string    `yaml:"-"` // "Exo.7.10b" is its second use there; "LXX." is the Septuagint
}

// TIPNRName is one spelling of a form of a name.
type TIPNRName struct {
	Name         string `yaml:"name,omitempty"`         // "Abiah"
	Translations string `yaml:"translations,omitempty"` // "KJV" or "ESV,NIV", or empty if they all agree
}

// ReadTIPNR reads tipnr.txt: notes, then the entries, then more notes.
func ReadTIPNR(file []byte) ([]TIPNREntry, error) {
	// The examples in the notes have no space after the "=".
	texts := strings.Split(string(file), "\n$========== ")[1:]
	if len(texts) == 0 {
		return nil, errors.New("tipnr.txt: the entries are missing")
	}

	listed, err := readInconsistencies()
	if err != nil {
		return nil, err
	}

	var entries []TIPNREntry

	for _, text := range texts {
		entry, err := readTIPNREntry(text)
		if err != nil {
			return nil, fmt.Errorf("tipnr.txt: %w", err)
		}

		correctTIPNRLinks(entry, listed.Relations["tipnr"])
		correctTIPNRNames(entry, listed.Names["tipnr"])
		splitTIPNRNames(entry, listed.Names["tipnr"])
		correctTIPNRVerses(entry, listed.Verses["tipnr"])

		entries = append(entries, entry)
	}

	if err := (tipnrEntries{entries, listed.Relations["tipnr"], listed.Names["tipnr"]}).check(); err != nil {
		return nil, fmt.Errorf("tipnr.txt: %w", err)
	}

	return entries, nil
}

// tipnrEntries is every entry in the file, with the corrections listed for them.
type tipnrEntries struct {
	entries   []TIPNREntry
	relations corrections
	names     corrections
}

// check returns the first rule that the entries break.
func (t tipnrEntries) check() error {
	rules := []func() error{
		t.familyLinksAreToEntries,
		t.markedNamesAreListed,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// familyLinksAreToEntries checks that every family link leads to an entry in the file.
// It allows a link listed with "", which is known to lead to none.
func (t tipnrEntries) familyLinksAreToEntries() error {
	ids := make(map[string]bool, len(t.entries))
	for _, entry := range t.entries {
		ids[entry.ID] = true
	}

	for _, entry := range t.entries {
		family := slices.Concat(entry.Fathers, entry.Mothers, entry.Siblings, entry.Partners, entry.Offspring)

		for _, link := range family {
			corrected, listed := t.relations[link.ID]
			known := listed && corrected == ""

			if !ids[link.ID] && !known {
				return fmt.Errorf("%s: %w: %q", entry.ID, errNoTIPNREntry, link.ID)
			}
		}
	}

	return nil
}

// markedNamesAreListed checks that every name with "(", ")" or "/" is in inconsistencies.yaml.
// It leaves out phrases, which start in lowercase: "men of/ Tob".
func (t tipnrEntries) markedNamesAreListed() error {
	for _, entry := range t.entries {
		for _, form := range entry.Forms {
			for _, name := range form.Names {
				if !strings.ContainsAny(name.Name, "()/") || !capitalized.MatchString(name.Name) {
					continue
				}

				if _, ok := t.names[name.Name]; !ok {
					return fmt.Errorf("%s: %w: %q", entry.ID, errNameNotListed, name.Name)
				}
			}
		}
	}

	return nil
}

// correctTIPNRLinks corrects an entry's family links in place.
func correctTIPNRLinks(entry TIPNREntry, listed corrections) {
	for _, links := range [][]TIPNRLink{entry.Fathers, entry.Mothers, entry.Siblings, entry.Partners, entry.Offspring} {
		for i := range links {
			links[i].ID = listed.correct(links[i].ID)
		}
	}
}

// correctTIPNRNames corrects the names of an entry's forms in place.
func correctTIPNRNames(entry TIPNREntry, listed corrections) {
	for _, form := range entry.Forms {
		for i := range form.Names {
			form.Names[i].Name = listed.correct(form.Names[i].Name)
		}
	}
}

// splitTIPNRNames splits names listed together, such as "Israelite,Israel", in place. It
// leaves a name listed with "" whole, such as "Zobah, in the vicinity of/ Hamath".
func splitTIPNRNames(entry TIPNREntry, listed corrections) {
	for i, form := range entry.Forms {
		var names []TIPNRName

		for _, name := range form.Names {
			parts := strings.Split(name.Name, ",")
			if _, whole := listed[name.Name]; whole {
				parts = []string{name.Name}
			}

			for _, part := range parts {
				if part != "" { // ",Asia"
					names = append(names, TIPNRName{Name: part, Translations: name.Translations})
				}
			}
		}

		entry.Forms[i].Names = names
	}
}

// correctTIPNRVerses corrects the verses of an entry's forms in place.
func correctTIPNRVerses(entry TIPNREntry, listed corrections) {
	for _, form := range entry.Forms {
		for i := range form.Verses {
			form.Verses[i] = correctTIPNRVerse(form.Verses[i], listed)
		}
	}
}

// correctTIPNRVerse corrects "Psa.52.0b", listed as "Ps.52.0". Only psalms are listed.
func correctTIPNRVerse(verse string, listed corrections) string {
	psalm, ok := strings.CutPrefix(verse, "Psa.")
	if !ok {
		return verse
	}

	number := strings.TrimRight(psalm, "abcde")
	letter := strings.TrimPrefix(psalm, number)
	corrected := listed.correct("Ps." + number)

	return "Psa." + strings.TrimPrefix(corrected, "Ps.") + letter
}

// readTIPNREntry reads the kind, the columns, then the forms and descriptions.
func readTIPNREntry(text string) (TIPNREntry, error) {
	kind, text, _ := strings.Cut(text, "\n")
	columns, text, _ := strings.Cut(text, "\n")

	entry, err := readTIPNRColumns(strings.TrimSpace(kind), columns)
	if err != nil {
		return TIPNREntry{}, err
	}

	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if line == "" {
			break // only notes follow
		}

		label, value, _ := strings.Cut(line, "=")
		value = strings.TrimSpace(value)

		switch {
		case strings.HasPrefix(line, "– Total\t"): // sums up the forms
		case strings.HasPrefix(line, "– "):
			form, err := readTIPNRForm(line)
			if err != nil {
				return TIPNREntry{}, fmt.Errorf("%s: %q: %w", entry.ID, line, err)
			}

			entry.Forms = append(entry.Forms, form)
		case label == "@Briefest":
			entry.Briefest = value
		case label == "@Brief", label == "@Short", label == "@Article": // written by an AI, so not kept
		case label == "@Ambiguity":
			entry.Ambiguity = value
		default:
			return TIPNREntry{}, fmt.Errorf("%s: unknown line: %q", entry.ID, line)
		}
	}

	return entry, nil
}

// readTIPNRColumns reads an entry's columns, whose meaning depends on its kind.
func readTIPNRColumns(kind, line string) (TIPNREntry, error) {
	columns := strings.Split(line, "\t")
	if len(columns) < 8 {
		return TIPNREntry{}, fmt.Errorf("%q: fewer than eight columns", line)
	}

	for i, column := range columns {
		columns[i] = strings.TrimSpace(column)
		if columns[i] == ">" { // an empty column
			columns[i] = ""
		}
	}

	id, _, _ := strings.Cut(columns[0], "=") // a Strong's number follows
	fathers, mothers, _ := strings.Cut(columns[2], "+")
	entry := TIPNREntry{ID: id, Kind: kind, Summary: strings.TrimPrefix(columns[7], "#")}

	switch kind {
	case "PERSON(s)":
		entry.Description = columns[1]
		entry.Fathers = readTIPNRLinks(fathers)
		entry.Mothers = readTIPNRLinks(mothers)
		entry.Siblings = readTIPNRLinks(columns[3])
		entry.Partners = readTIPNRLinks(columns[4])
		entry.Offspring = readTIPNRLinks(columns[5])
		entry.Tribe = columns[6]
	case "PLACE+PERSON":
		entry.OpenBibleName = columns[1]
		entry.Fathers = readTIPNRLinks(fathers)
		entry.Mothers = readTIPNRLinks(mothers)
	case "PLACE":
		entry.OpenBibleName = columns[1]
	case "OTHER", "EXCLUDED OTHER":
		entry.Description = columns[1]
	default:
		return TIPNREntry{}, fmt.Errorf("%s: unknown kind: %q", id, kind)
	}

	return entry, nil
}

// readTIPNRLinks reads links such as "Canaan@Gen.9.18-1Ch(d), Ham@Gen.5.32-1Ch".
func readTIPNRLinks(text string) []TIPNRLink {
	var links []TIPNRLink

	for link := range strings.SplitSeq(text, ",") {
		link = strings.TrimSpace(link)
		if link == "" {
			continue
		}

		id, mark, _ := strings.Cut(link, "(")

		links = append(links, TIPNRLink{ID: id, Mark: strings.TrimSuffix(mark, ")")})
	}

	return links
}

// readTIPNRForm reads a line such as "– Named<tab>…<tab>…<tab>Aaron<tab>Exo.4.14".
func readTIPNRForm(line string) (TIPNRForm, error) {
	columns := strings.Split(strings.TrimPrefix(line, "– "), "\t")
	if len(columns) < 5 {
		return TIPNRForm{}, errors.New("fewer than five columns")
	}

	return TIPNRForm{
		Significance: strings.TrimSpace(columns[0]),
		Names:        readTIPNRNames(columns[3]),
		Verses:       readTIPNRVerses(columns[4]),
	}, nil
}

// readTIPNRNames reads names such as "Abiah =KJV; his father =ESV".
func readTIPNRNames(text string) []TIPNRName {
	var names []TIPNRName

	for part := range strings.SplitSeq(text, ";") {
		name, translations, _ := strings.Cut(part, "=")

		name = strings.TrimSpace(name)
		if name == "" || name == "[ ]" { // no name
			continue
		}

		names = append(names, TIPNRName{Name: name, Translations: strings.TrimSpace(translations)})
	}

	return names
}

// readTIPNRVerses reads verses such as "Exo.7.10a; Exo.7.10b" or "Num.13.8,16".
func readTIPNRVerses(text string) []string {
	var (
		verses  []string
		chapter string // "Num.13."
	)

	for verse := range strings.SplitSeq(strings.ReplaceAll(text, ",", ";"), ";") {
		verse = strings.TrimSpace(verse)
		if verse == "" || verse == "etc" { // TIPNR cut the list short
			continue
		}

		if !strings.Contains(verse, ".") {
			verse = chapter + verse
		}

		verses = append(verses, verse)
		chapter = verse[:strings.LastIndex(verse, ".")+1]
	}

	return verses
}
