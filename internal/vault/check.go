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
	border  = "border"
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
	"borders": border,
}

// allTypes lists every note type.
var allTypes = []string{chapter, person, place, group, event, period, border}

var (
	slug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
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
	checkBorderStyles(notes, report)

	for _, n := range notes {
		checkName(n, report)

		noteType, ok := noteTypes[strings.Split(n.Path, "/")[0]]
		if !ok {
			report(n, "is outside the vault's folders (%s)", strings.Join(folderNames(), ", "))

			continue
		}

		checkSchema(n, noteType, report)
		checkChronology(n, report)
		checkLinkForms(n, report)
		checkVerseLinks(n, byName, report)
		checkFollows(n, byName, report)

		if noteType == chapter {
			checkVerses(n, report)
			checkHighlights(n, report)
			checkScores(n, report)
		}

		if noteType == border {
			checkBorder(n, byName, report)
		}

		if noteType == person {
			checkBothSides(n, "spouse", byName, report)
			checkBothSides(n, "sibling", byName, report)
		}

		if noteType == place {
			checkBothSides(n, "said_to_be_the_same_as", byName, report)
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

// checkSchema reports how a note's properties break its type's schema.
func checkSchema(n Note, noteType string, report reporter) {
	for _, message := range loaded.problems(noteType, n.Properties) {
		report(n, "%s", message)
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

// checkBothSides reports a note named in property, such as a spouse or a
// sibling, whose note does not list this one back. A note that does not exist
// yet is not checked.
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

// minBorderPlaces is the fewest places that make an outline.
const minBorderPlaces = 3

// checkBorder reports a border whose region or places have no note, or that
// names too few places for an outline. Unlike other links, these may not
// dangle: borders are added after their chapter is imported.
func checkBorder(n Note, byName map[string]Note, report reporter) {
	places := 0

	for _, link := range n.Links {
		if link.In != InProperty || (link.Property != "border_of" && link.Property != "border_places") {
			continue
		}

		if link.Property == "border_places" {
			places++
		}

		if _, ok := byName[link.Target]; !ok {
			report(n, "%s %q has no note", link.Property, link.Target)
		}
	}

	if places < minBorderPlaces && !isEmpty(n.Properties["border_places"]) {
		report(n, "border_places names %d places: an outline needs at least %d", places, minBorderPlaces)
	}
}

// checkBorderStyles reports border notes of one region that share a style,
// so their outlines would look alike on its map.
func checkBorderStyles(notes []Note, report reporter) {
	type key struct {
		region string
		style  int
	}

	sharing := map[key][]string{}

	for _, n := range notes {
		region, regionOK := n.Properties["border_of"].(string)
		style, styleOK := n.Properties["style"].(int)

		if regionOK && styleOK {
			k := key{region, style}
			sharing[k] = append(sharing[k], n.Name)
		}
	}

	for _, n := range notes {
		region, _ := n.Properties["border_of"].(string)
		style, _ := n.Properties["style"].(int)

		others := slices.DeleteFunc(slices.Clone(sharing[key{region, style}]), func(name string) bool { return name == n.Name })
		if len(others) > 0 {
			sort.Strings(others)
			report(n, "style %d is also used by %s, another border of %s", style, strings.Join(others, ", "), region)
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
