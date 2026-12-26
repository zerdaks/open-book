package legacybrief

import (
	"fmt"
	"strings"

	"github.com/zerdaks/open-book/internal/library"
)

// Markdown renders the brief for the agent to read: the verses, each with the
// names and cross-references the sources record in it, then the record of
// every entity involved, grouped by source. A record shows the fields that
// fill a property in the note schemas of internal/vault, with its names, IDs and
// short descriptions; nothing else reaches the vault, so nothing else is shown.
func (b Brief) Markdown() string {
	var w writer

	w.linef("# %s", b.Name)
	w.linef("")
	w.linef("What the sources say about %s, gathered by `just import %s`. Nothing here is chosen: "+
		"where sources differ, each is listed.", b.Name, b.Slug)

	w.linef("")
	w.linef("## Verses")

	for _, v := range b.Verses {
		b.verse(&w, v)
	}

	b.tipnr(&w)
	b.theographic(&w)
	b.geocoding(&w)

	return w.String()
}

func (b Brief) verse(w *writer, v Verse) {
	w.linef("")
	w.linef("### Verse %d", v.Number)
	w.linef("")
	w.linef("%s", v.Text)

	if len(v.Names) > 0 {
		w.linef("")
		w.linef("TIPNR names:")

		for _, n := range v.Names {
			w.linef("- %q%s: %s", n.Form, occurrence(n.Occurrence), n.ID)
		}
	}

	b.ids(w, "Theographic people", v.TheographicPeople)
	b.ids(w, "Theographic places", v.TheographicPlaces)
	b.ids(w, "Theographic events", v.TheographicEvents)

	if len(v.AncientPlaces) > 0 {
		w.linef("")
		w.linef("OpenBible.info places: %s", strings.Join(v.AncientPlaces, ", "))
	}

	if len(v.CrossReferences) > 0 {
		w.linef("")
		w.linef("Cross-references:")

		for _, c := range v.CrossReferences {
			w.linef("- %s (%s)", span(c), votes(c.Votes))
		}
	}
}

// ids writes a verse's line of Theographic records, if it has any.
func (b Brief) ids(w *writer, label string, ids []string) {
	if len(ids) > 0 {
		w.linef("")
		w.linef("%s: %s", label, b.list(ids))
	}
}

func (b Brief) tipnr(w *writer) {
	if len(b.TIPNR) == 0 {
		return
	}

	w.linef("")
	w.linef("## TIPNR")

	for _, e := range b.TIPNR {
		w.linef("")
		w.linef("### %s", e.ID)
		w.linef("")
		w.field("kind", e.Kind)
		w.field("description", e.Description)
		w.field("briefest", e.Briefest)
		w.field("fathers", relations(e.Fathers))
		w.field("mothers", relations(e.Mothers))
		w.field("siblings", relations(e.Siblings))
		w.field("partners", relations(e.Partners))
		w.field("tribe", e.Tribe)

		forms := make([]string, 0, len(e.Forms))
		for _, f := range e.Forms {
			forms = append(forms, fmt.Sprintf("%s (%s)", f.Name, f.Significance))
		}

		w.field("forms", strings.Join(forms, ", "))
		w.field("shares its name with", sharing(b.SharedNames[e.ID]))
	}
}

// sharing lists the other entities that share a name, each with its
// description, such as "Shelah@Gen.38.5-1Ch (Man living at the time of Egypt
// and Wilderness)".
func sharing(others []library.TIPNREntity) string {
	items := make([]string, 0, len(others))

	for _, e := range others {
		if e.Description == "" {
			items = append(items, e.ID)
		} else {
			items = append(items, fmt.Sprintf("%s (%s)", e.ID, e.Description))
		}
	}

	return strings.Join(items, ", ")
}

func (b Brief) theographic(w *writer) {
	if len(b.TheographicPeople)+len(b.TheographicPlaces)+len(b.TheographicEvents)+len(b.TheographicGroups) == 0 {
		return
	}

	w.linef("")
	w.linef("## Theographic")

	for _, p := range b.TheographicPeople {
		w.linef("")
		w.linef("### Person %s", p.Lookup)
		w.linef("")
		w.field("name", p.Name)
		w.field("display title", p.DisplayTitle)
		w.field("also called", p.AlsoCalled)
		w.field("surname", p.Surname)
		w.field("gender", p.Gender)
		w.field("birth year", p.BirthYear)
		w.field("birth place", b.list(p.BirthPlace))
		w.field("death year", p.DeathYear)
		w.field("death place", b.list(p.DeathPlace))
		w.field("father", b.list(p.Father))
		w.field("mother", b.list(p.Mother))
		w.field("partners", b.list(p.Partners))
		w.field("siblings", b.list(p.Siblings))
		w.field("half-siblings, same father", b.list(p.HalfSiblingsSameFather))
		w.field("half-siblings, same mother", b.list(p.HalfSiblingsSameMother))
		w.field("member of", b.list(p.MemberOf))
	}

	for _, g := range b.TheographicGroups {
		w.linef("")
		w.linef("### Group %s", g.Name)

		if len(g.PartOf) > 0 {
			w.linef("")
			w.field("part of", b.list(g.PartOf))
		}
	}

	for _, p := range b.TheographicPlaces {
		w.linef("")
		w.linef("### Place %s", p.Lookup)
		w.linef("")
		w.field("name", p.DisplayTitle)
		w.field("ESV name", p.ESVName)
		w.field("KJV name", p.KJVName)
		w.field("aliases", p.Aliases)
		w.field("other names", b.list(p.OtherNames))
		w.field("feature type", p.FeatureType)
		w.field("part of", b.list(p.PartOf))
		w.field("OpenBible.info place", p.OpenBibleID())

		if p.Latitude != "" {
			w.field("coordinates", p.Latitude+", "+p.Longitude)
		}
	}

	for _, e := range b.TheographicEvents {
		w.linef("")
		w.linef("### Event %s", e.Title)
		w.linef("")
		w.field("start date", e.StartDate)
		w.field("duration", e.Duration)
		w.field("participants", b.list(e.Participants))
		w.field("groups", b.list(e.Groups))
		w.field("locations", b.list(e.Locations))
		w.field("part of", b.list(e.PartOf))
		w.field("predecessor", b.list(e.Predecessor))
		w.field("verses", b.list(e.Verses))
	}
}

func (b Brief) geocoding(w *writer) {
	if len(b.AncientPlaces) == 0 {
		return
	}

	modern := make(map[string]library.ModernPlace, len(b.ModernPlaces))
	for _, m := range b.ModernPlaces {
		modern[m.ID] = m
	}

	w.linef("")
	w.linef("## OpenBible.info geocoding")

	for _, p := range b.AncientPlaces {
		w.linef("")
		w.linef("### %s (%s)", p.Name, p.ID)
		w.linef("")
		w.field("types", strings.Join(p.Types, ", "))
		w.field("TIPNR", strings.Join(p.TIPNR, ", "))
		w.field("Wikidata", strings.Join(p.Wikidata, ", "))

		if len(p.Identifications) > 0 {
			w.linef("- candidate sites, most likely first:")
		}

		for _, i := range p.Identifications {
			site := i.Source + " " + i.ID
			if m, ok := modern[i.ID]; ok {
				site = fmt.Sprintf("%s (%s)", m.Name, m.ID)
				if m.Wikidata != "" {
					site += ", Wikidata " + m.Wikidata
				}
			}

			w.linef("  - %s: confidence %d, longitude and latitude %s", site, i.Score, orNone(i.LonLat))
		}
	}
}

// list joins record ids, each with its label when the record is known, such
// as "recH5aFqTzpwfDSRi (lot_1830)".
func (b Brief) list(ids []string) string {
	labelled := make([]string, 0, len(ids))

	for _, id := range ids {
		if label, ok := b.labels[id]; ok {
			id = fmt.Sprintf("%s (%s)", label, id)
		}

		labelled = append(labelled, id)
	}

	return strings.Join(labelled, ", ")
}

func relations(rs []library.Relation) string {
	out := make([]string, 0, len(rs))

	for _, r := range rs {
		if r.Marks != "" {
			out = append(out, fmt.Sprintf("%s (%s)", r.ID, r.Marks))
		} else {
			out = append(out, r.ID)
		}
	}

	return strings.Join(out, ", ")
}

// occurrence describes which use of a name in a verse is meant.
func occurrence(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return " (1st)"
	case 2:
		return " (2nd)"
	case 3:
		return " (3rd)"
	default:
		return fmt.Sprintf(" (%dth)", n)
	}
}

// votes writes a vote count, such as "1 vote" or "-3 votes".
func votes(n int) string {
	if n == 1 {
		return "1 vote"
	}

	return fmt.Sprintf("%d votes", n)
}

// span writes a cross-reference's target, such as "Ps.45.10-Ps.45.11".
func span(c library.CrossReference) string {
	if c.To == c.ToEnd {
		return c.To.String()
	}

	return c.To.String() + "-" + c.ToEnd.String()
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}

	return s
}

// writer builds the Markdown, one line at a time.
type writer struct{ strings.Builder }

func (w *writer) linef(format string, args ...any) {
	fmt.Fprintf(&w.Builder, format, args...)
	_ = w.WriteByte('\n') // a strings.Builder never fails to write
}

// field writes a list item for a value, and nothing for an empty one.
func (w *writer) field(name, value string) {
	if value != "" {
		w.linef("- %s: %s", name, value)
	}
}
