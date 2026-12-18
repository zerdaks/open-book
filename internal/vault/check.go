package vault

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Problem is one way a note breaks the conventions in agent/conventions.md.
type Problem struct {
	// Path is the note's path within the vault.
	Path string
	// Message says what is wrong.
	Message string
}

func (p Problem) String() string {
	return p.Path + ": " + p.Message
}

// Note types, as named by instance_of and the folders that hold them.
const (
	chapter = "chapter"
	person  = "person"
	place   = "place"
	group   = "group"
	event   = "event"
	period  = "period"
)

// noteTypes maps each top-level folder of the vault to the type of note it
// holds.
var noteTypes = map[string]string{
	"bible":   chapter,
	"people":  person,
	"places":  place,
	"groups":  group,
	"events":  event,
	"periods": period,
}

var annotationTypes = []string{person, place, group, event, period}

// property is one row of the property table in agent/schemas/notes.md.
type property struct {
	// types lists the note types that may store the property.
	types []string
	// required is true if every note of those types must have it.
	required bool
	// value is the form its value takes.
	value valueKind
}

// valueKind is a form of property value, from the Value column of the
// property table.
type valueKind int

const (
	// anyValue is not checked here: instance_of and chronology have their
	// own checks.
	anyValue valueKind = iota
	linkValue
	linksValue
	yearValue
	coordinatesValue
	confidenceValue
	countValue
	textsValue
	textValue
	certaintyValue
	itemIDValue
)

// valueForms says what each kind of value must be, for its problem message.
var valueForms = map[valueKind]string{
	linkValue:        `a link, such as "[[terah]]"`,
	linksValue:       `a list of links, such as - "[[hebrews]]"`,
	yearValue:        "a year, such as -2166",
	coordinatesValue: "a latitude and a longitude, such as [36.8667, 39.0333]",
	confidenceValue:  "a whole number from 0 to 1000",
	countValue:       "a whole number above 0",
	textsValue:       "a list of text",
	textValue:        "text",
	certaintyValue:   `"probable" or "possible"`,
	itemIDValue:      "an item ID, such as Q9181",
}

// properties is the property table in agent/schemas/notes.md.
var properties = map[string]property{
	"aliases":               {types: append([]string{chapter}, annotationTypes...), required: true, value: textsValue},
	"instance_of":           {types: annotationTypes, required: true},
	"father":                {types: []string{person}, value: linkValue},
	"mother":                {types: []string{person}, value: linkValue},
	"spouse":                {types: []string{person}, value: linksValue},
	"sibling":               {types: []string{person}, value: linksValue},
	"date_of_birth":         {types: []string{person}, value: yearValue},
	"date_of_death":         {types: []string{person}, value: yearValue},
	"place_of_birth":        {types: []string{person}, value: linkValue},
	"place_of_death":        {types: []string{person}, value: linkValue},
	"member_of":             {types: []string{person}, value: linksValue},
	"part_of":               {types: []string{group, event}, value: linkValue},
	"located_in":            {types: []string{place}, value: linkValue},
	"place_type":            {types: []string{place}, value: textsValue},
	"coordinate_location":   {types: []string{place}, value: coordinatesValue},
	"coordinate_confidence": {types: []string{place}, value: confidenceValue},
	"verse_count":           {types: []string{person, place}, value: countValue},
	"participant":           {types: []string{event}, value: linksValue},
	"location":              {types: []string{event}, value: linksValue},
	"time_period":           {types: []string{event}, value: linkValue},
	"follows":               {types: []string{event, period}, value: linkValue},
	"verses":                {types: []string{event}, value: linksValue},
	"point_in_time":         {types: []string{event, period}, value: yearValue},
	"start_time":            {types: []string{event, period}, value: yearValue},
	"end_time":              {types: []string{event, period}, value: yearValue},
	"chronology":            {types: []string{person, event, period}},
	"sources":               {types: annotationTypes, required: true, value: textsValue},
	"certainty":             {types: annotationTypes, value: certaintyValue},
	"wikidata":              {types: annotationTypes, value: itemIDValue},
	"theographic_id":        {types: annotationTypes, value: textValue},
	"tipnr_id":              {types: []string{person, place}, value: textValue},
}

// dateProperties lists the properties that hold a date.
var dateProperties = []string{"date_of_birth", "date_of_death", "point_in_time", "start_time", "end_time"}

// IsDate reports whether a property holds a date.
func IsDate(property string) bool {
	return slices.Contains(dateProperties, property)
}

// inverses maps a relationship that is derived, never stored, to the
// property whose inverse it is.
var inverses = map[string]string{
	"child":          "father and mother",
	"children":       "father and mother",
	"member":         "member_of",
	"members":        "member_of",
	"has_part":       "part_of",
	"has_parts":      "part_of",
	"contains":       "located_in",
	"participant_in": "participant",
	"events":         "participant and location",
	"followed_by":    "follows",
}

var (
	slug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	// oneLink matches a value that is a single wikilink and nothing else.
	oneLink = regexp.MustCompile(`^\[\[[^\[\]]+\]\]$`)
	itemID  = regexp.MustCompile(`^Q[0-9]+$`)
)

// Check reports every way the notes break the conventions, sorted by path.
// It changes nothing.
func Check(notes []Note) []Problem {
	var problems []Problem

	report := func(n Note, format string, args ...any) {
		problems = append(problems, Problem{Path: n.Path, Message: fmt.Sprintf(format, args...)})
	}

	byName := map[string]Note{}
	for _, n := range notes {
		byName[n.Name] = n
	}

	checkDuplicateNames(notes, report)

	for _, n := range notes {
		checkName(n, report)

		noteType, ok := noteTypes[strings.Split(n.Path, "/")[0]]
		if !ok {
			report(n, "is outside the vault's folders (%s)", strings.Join(folderNames(), ", "))

			continue
		}

		checkProperties(n, noteType, report)
		checkValues(n, report)
		checkChronology(n, report)
		checkLinkForms(n, report)
		checkVerseLinks(n, byName, report)
		checkFollows(n, byName, report)

		if noteType == chapter {
			checkVerses(n, report)
			checkHighlights(n, report)
			checkScores(n, report)
		}

		if noteType == person {
			checkBothSides(n, "spouse", byName, report)
			checkBothSides(n, "sibling", byName, report)
		}
	}

	sort.SliceStable(problems, func(i, j int) bool { return problems[i].Path < problems[j].Path })

	return problems
}

type reporter func(n Note, format string, args ...any)

// checkDuplicateNames reports notes that share a name, since Obsidian
// resolves a link by name alone.
func checkDuplicateNames(notes []Note, report reporter) {
	paths := map[string][]string{}
	for _, n := range notes {
		paths[n.Name] = append(paths[n.Name], n.Path)
	}

	for _, n := range notes {
		if others := paths[n.Name]; len(others) > 1 {
			report(n, "name %q is shared by %s", n.Name, strings.Join(others, ", "))
		}
	}
}

// checkName reports a file or folder name that is not a slug.
func checkName(n Note, report reporter) {
	for part := range strings.SplitSeq(strings.TrimSuffix(n.Path, ".md"), "/") {
		if !slug.MatchString(part) {
			report(n, "%q is not a slug: use lowercase letters, digits and single hyphens", part)
		}
	}
}

// checkProperties reports required properties that are missing, properties
// that are unknown or stored in the wrong type of note, and inverses.
func checkProperties(n Note, noteType string, report reporter) {
	names := make([]string, 0, len(n.Properties))
	for name := range n.Properties {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		if of, ok := inverses[name]; ok {
			report(n, "%q is the inverse of %s: it is derived, never stored", name, of)

			continue
		}

		p, ok := properties[name]
		if !ok {
			report(n, "unknown property %q", name)

			continue
		}

		if !slices.Contains(p.types, noteType) {
			report(n, "property %q is not stored in a %s note", name, noteType)
		}
	}

	required := make([]string, 0, len(properties))
	for name, p := range properties {
		if p.required && slices.Contains(p.types, noteType) {
			required = append(required, name)
		}
	}

	sort.Strings(required)

	for _, name := range required {
		if isEmpty(n.Properties[name]) {
			report(n, "missing required property %q", name)
		}
	}

	if noteType != chapter {
		if got, ok := n.Properties["instance_of"].(string); ok && got != noteType {
			report(n, "instance_of is %q, but the note is in the folder for %s notes", got, noteType)
		}
	}
}

// checkValues reports property values that do not have the form the property
// table gives them. An empty value is left to checkProperties, and
// coordinate_location: [] records that a place has no site.
func checkValues(n Note, report reporter) {
	names := make([]string, 0, len(n.Properties))
	for name := range n.Properties {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		value := n.Properties[name]
		kind := properties[name].value

		if kind != anyValue && !isEmpty(value) && !hasForm(kind, value) {
			report(n, "%q must be %s", name, valueForms[kind])
		}
	}
}

// hasForm reports whether a value, which is not empty, has the form kind.
func hasForm(kind valueKind, value any) bool {
	switch kind {
	case linkValue:
		s, ok := value.(string)

		return ok && oneLink.MatchString(s)
	case linksValue:
		return eachItem(value, func(item any) bool { return hasForm(linkValue, item) })
	case yearValue:
		_, ok := value.(int)

		return ok
	case coordinatesValue:
		at, ok := value.([]any)
		if !ok || len(at) != 2 {
			return false
		}

		lat, latOK := number(at[0])
		lon, lonOK := number(at[1])

		return latOK && lonOK && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
	case confidenceValue:
		c, ok := value.(int)

		return ok && c >= 0 && c <= 1000
	case countValue:
		c, ok := value.(int)

		return ok && c > 0
	case textsValue:
		return eachItem(value, func(item any) bool { return hasForm(textValue, item) })
	case textValue:
		s, ok := value.(string)

		return ok && s != ""
	case certaintyValue:
		return value == "probable" || value == "possible"
	case itemIDValue:
		s, ok := value.(string)

		return ok && itemID.MatchString(s)
	default:
		return true
	}
}

// eachItem reports whether value is a list whose every item passes ok.
func eachItem(value any, ok func(any) bool) bool {
	items, isList := value.([]any)

	return isList && !slices.ContainsFunc(items, func(item any) bool { return !ok(item) })
}

// number returns a YAML number, whole or not, as a float.
func number(value any) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}

// checkChronology reports dates without the label that says which chronology
// they follow, and the label without a date.
func checkChronology(n Note, report reporter) {
	dated := false
	for name := range n.Properties {
		dated = dated || IsDate(name)
	}

	label, labelled := n.Properties["chronology"]

	switch {
	case dated && label != "traditional":
		report(n, `has a date, so "chronology" must be "traditional"`)
	case labelled && !dated:
		report(n, `has "chronology" but no date`)
	}
}

// isEmpty reports whether a property value is absent or holds nothing.
func isEmpty(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	default:
		return false
	}
}

// checkLinkForms reports link and tag forms the conventions do not use, and
// links in text that carry no display text.
func checkLinkForms(n Note, report reporter) {
	for _, link := range n.Links {
		switch {
		case link.Form == Embed:
			report(n, "embed of %q: the conventions use links, not embeds", link.Target)
		case link.Form == MarkdownLink:
			report(n, "Markdown link to %q: the conventions use wikilinks", link.Target)
		case link.Heading != "":
			report(n, "link to heading %q of %q: link to a note or a verse", link.Heading, link.Target)
		case link.In != InProperty && link.Text == "":
			report(n, "link to %q has no display text", link.Target)
		}
	}

	for _, tag := range n.Tags {
		report(n, "tag #%s: the conventions do not use tags", tag)
	}
}

// checkVerseLinks reports links to a verse that an imported chapter does not
// have. Links to chapters not yet imported are allowed.
func checkVerseLinks(n Note, byName map[string]Note, report reporter) {
	for _, link := range n.Links {
		if link.Block == "" {
			continue
		}

		target, ok := byName[link.Target]
		if !ok {
			continue
		}

		if !slices.ContainsFunc(target.Verses, func(v Verse) bool { return v.BlockID == link.Block }) {
			report(n, "link to %q: %s has no block ^%s", link.Target+"#^"+link.Block, target.Path, link.Block)
		}
	}
}

// checkFollows reports an event or period dated before the one it follows.
func checkFollows(n Note, byName map[string]Note, report reporter) {
	year, dated := n.Year()

	for _, link := range n.Links {
		if link.In != InProperty || link.Property != "follows" {
			continue
		}

		if before, ok := byName[link.Target].Year(); ok && dated && year < before {
			report(n, "is dated %d, before %q in %d, which it follows", year, link.Target, before)
		}
	}
}

// checkVerses reports verse paragraphs that do not start with the next verse
// number or do not end with that verse's block ID.
func checkVerses(n Note, report reporter) {
	if len(n.Verses) == 0 {
		report(n, "chapter has no verses")
	}

	for i, v := range n.Verses {
		want := i + 1

		switch {
		case v.Number == 0:
			report(n, "verse paragraph %d does not start with a verse number", want)
		case v.Number != want:
			report(n, "verse paragraph %d starts with %d, not %d", want, v.Number, want)
		}

		if wantID := strings.TrimPrefix(VerseBlockID(want), "^"); v.BlockID != wantID {
			report(n, "verse %d ends with block ID %q, not %q", want, blockIDText(v.BlockID), "^"+wantID)
		}
	}
}

// highlightInLink matches a highlight that starts or ends inside a link.
var highlightInLink = regexp.MustCompile(`\[\[[^\[\]]*==`)

// checkHighlights reports highlights that Obsidian would not show.
func checkHighlights(n Note, report reporter) {
	for _, v := range n.Verses {
		// Every second part is highlighted.
		parts := strings.Split(v.Text, HighlightMark)

		if len(parts)%2 == 0 {
			report(n, "verse %d has a highlight that is not closed", v.Number)

			continue
		}

		for i := 1; i < len(parts); i += 2 {
			if words := parts[i]; words == "" || words != strings.TrimSpace(words) {
				report(n, "verse %d highlights %q: start and end a highlight with a word", v.Number, words)
			}
		}

		if highlightInLink.MatchString(v.Text) {
			report(n, "verse %d has a highlight inside a link: highlight the whole link", v.Number)
		}
	}
}

// checkScores reports cross-references without their score, or in a row
// that does not name its verse.
func checkScores(n Note, report reporter) {
	for _, link := range n.Links {
		if link.In == InCrossReferences && link.Verse == 0 {
			report(n, `cross-reference to %q is in a row that does not start with "Verse N:"`, link.Target+"#^"+link.Block)
		}

		if link.In == InCrossReferences && link.Score == "" {
			report(n, "cross-reference to %q has no score after it, such as (24)", link.Target+"#^"+link.Block)
		}
	}
}

func blockIDText(id string) string {
	if id == "" {
		return "(none)"
	}

	return "^" + id
}

// checkBothSides reports a person named in property, such as a spouse or a
// sibling, whose note does not list this person back. A person whose note
// does not exist yet is not checked.
func checkBothSides(n Note, property string, byName map[string]Note, report reporter) {
	for _, link := range n.Links {
		if link.Property != property {
			continue
		}

		other, ok := byName[link.Target]
		if !ok {
			continue
		}

		listsBack := slices.ContainsFunc(other.Links, func(l Link) bool {
			return l.Property == property && l.Target == n.Name
		})
		if !listsBack {
			report(n, "%s %q does not list %q as %s", property, link.Target, n.Name, property)
		}
	}
}

func folderNames() []string {
	names := make([]string, 0, len(noteTypes))
	for folder := range noteTypes {
		names = append(names, folder+"/")
	}

	sort.Strings(names)

	return names
}
