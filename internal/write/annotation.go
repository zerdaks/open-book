package write

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/sources"
	"github.com/zerdaks/open-book/internal/vault"
)

// annotation writes one entity's note from its whole record in each source.
func (w *writer) annotation(e *entity, body string) (string, error) {
	names, err := w.names(e)
	if err != nil {
		return "", err
	}

	f := facts{writer: w, entity: e, settled: map[string]bool{}}
	f.add("aliases", list(names, text))
	f.add("instance_of", text(string(e.kind)))

	switch e.kind {
	case person:
		f.person()
	case place:
		f.place()
	case group:
		groups := pick(w.records.groups, e.Theographic)
		f.one("part_of", claimsOf(groups, func(g sources.TheographicGroup) []string { return g.PartOf }), group)
	case event, period:
		f.event()
	}

	if f.err != nil {
		return "", f.err
	}

	for _, name := range sortedKeys(e.Choose) {
		if !f.settled[name] {
			return "", f.fail("chooses %s, which is not a choice for a %s", name, e.kind)
		}
	}

	f.chronology()
	f.provenance()

	names = names[:0]
	for _, p := range f.properties {
		names = append(names, p.name)
	}

	w.written = append(w.written, written{e, names})

	return note(f.properties, body)
}

// facts collects the properties of one entity's note, in the order of the
// properties in its type's schema, such as internal/vault/person.schema.yaml.
type facts struct {
	*writer

	entity     *entity
	properties []property
	// geocoded is true once a fact from OpenBible.info was written.
	geocoded bool
	// sameAsSource is true once said_to_be_the_same_as was written, which TIPNR
	// gives.
	sameAsSource bool
	// settled holds the properties the entity's choices can settle.
	settled map[string]bool
	err     error
}

func (f *facts) add(name string, value *yaml.Node) {
	f.properties = append(f.properties, property{name, value})
}

func (f *facts) fail(format string, args ...any) error {
	return fmt.Errorf("%w: %s: %q %s", errDecision, f.entity.chapter, f.entity.name, fmt.Sprintf(format, args...))
}

func (f *facts) undecidedf(property, format string, args ...any) {
	f.leavef("%s: %s: %s", f.entity.name, property, fmt.Sprintf(format, args...))
}

func (f *facts) person() {
	people, t := pick(f.records.people, f.entity.Theographic), f.records.tipnr[f.entity.TIPNR]
	claims := func(property func(sources.TheographicPerson) []string) []claim { return claimsOf(people, property) }

	f.one("father", append(claims(func(p sources.TheographicPerson) []string { return p.Father }), tipnrClaims(t.Fathers)...), person)
	f.one("mother", append(claims(func(p sources.TheographicPerson) []string { return p.Mother }), tipnrClaims(t.Mothers)...), person)
	f.many("spouse", f.records.spouses(f.entity), person)
	f.many("sibling", f.records.siblings(f.entity), person)

	births, deaths := make([]string, 0, len(people)), make([]string, 0, len(people))

	for _, p := range people {
		births, deaths = append(births, p.BirthYear), append(deaths, p.DeathYear)
	}

	f.year("date_of_birth", births)
	f.year("date_of_death", deaths)
	f.one("place_of_birth", claims(func(p sources.TheographicPerson) []string { return p.BirthPlace }), place)
	f.one("place_of_death", claims(func(p sources.TheographicPerson) []string { return p.DeathPlace }), place)

	groups := claims(func(p sources.TheographicPerson) []string { return p.MemberOf })
	if tribe, certain := tribeOf(t); tribe != "" {
		groups = append(groups, claim{source: tipnrSource, id: tribe, certain: certain})
	}

	f.many("member_of", groups, group)

	verses := make([][]string, 0, len(people))
	for _, p := range people {
		verses = append(verses, p.Verses)
	}

	f.verseCount(verses)
}

func (f *facts) place() {
	places := pick(f.records.places, f.entity.Theographic)
	f.one("located_in", claimsOf(places, func(p sources.TheographicPlace) []string { return p.PartOf }), place)
	f.sameAs()

	if types := f.records.ancient[f.entity.OpenBible].Types; len(types) > 0 {
		f.add("place_type", list(types, text))
		f.geocoded = true
	}

	f.coordinates()

	verses := make([][]string, 0, len(places))
	for _, p := range places {
		verses = append(verses, p.Verses)
	}

	f.verseCount(verses)
}

// coordinates writes a place's location from OpenBible.info and its confidence
// in it, unless the decisions leave it out.
// sameAs writes the places a decision says this one may be, from either side,
// since the relation holds both ways.
func (f *facts) sameAs() {
	var links []string

	for _, name := range f.entity.SameAs {
		other := f.decisions.byName[name]
		if other == nil || other.kind != place {
			f.err = f.fail("is said to be the same as %q, which is no place", name)

			return
		}

		links = appendNew(links, noteLink(other))
	}

	for _, other := range f.decisions.entities {
		if other.kind == place && slices.Contains(other.SameAs, f.entity.name) {
			links = appendNew(links, noteLink(other))
		}
	}

	if len(links) > 0 {
		slices.Sort(links)
		f.add("said_to_be_the_same_as", list(links, quoted))
		f.sameAsSource = true
	}
}

func (f *facts) coordinates() {
	if f.entity.OpenBible == "" && f.entity.Site != "" {
		f.err = f.fail("has a site but no openbible, given or linked")

		return
	}

	if f.omitted("coordinate_location") || f.entity.OpenBible == "" {
		return
	}

	site, ok := f.site()
	if !ok {
		return
	}

	if value, ok := coordinates(site.LonLat); ok {
		f.add("coordinate_location", value)
		f.add("coordinate_confidence", number(site.Score))
		f.geocoded = true
	}
}

// verseCount writes how many verses name the entity in the whole Bible: the
// distinct verses of all its Theographic records, so that a verse two records
// share counts once. It writes nothing when the records name no verse.
func (f *facts) verseCount(records [][]string) {
	seen := map[string]bool{}

	for _, verses := range records {
		for _, v := range verses {
			seen[v] = true
		}
	}

	if len(seen) > 0 {
		f.add("verse_count", number(len(seen)))
	}
}

// site returns the candidate site the decisions name, or the only one there is.
func (f *facts) site() (sources.Identification, bool) {
	var sites []sources.Identification

	for _, i := range f.records.ancient[f.entity.OpenBible].Identifications {
		// A site can be proposed more than once, the most likely first.
		if !slices.ContainsFunc(sites, func(s sources.Identification) bool { return s.ID == i.ID }) {
			sites = append(sites, i)
		}
	}

	if f.entity.Site != "" {
		for _, s := range sites {
			if s.ID == f.entity.Site {
				return s, true
			}
		}

		f.err = f.fail("has the site %s, which %s does not propose for %s", f.entity.Site, geocodingSource,
			f.entity.OpenBible)

		return sources.Identification{}, false
	}

	if len(sites) == 1 {
		return sites[0], true
	}

	if len(sites) > 1 {
		f.undecidedf("coordinate_location", "%s proposes %d sites: name one as site, or choose []", geocodingSource, len(sites))
	}

	return sources.Identification{}, false
}

func (f *facts) event() {
	events := pick(f.records.events, f.entity.Theographic)
	claims := func(property func(sources.TheographicEvent) []string) []claim { return claimsOf(events, property) }

	// An event is part of a larger event, or lies in a period.
	larger := claims(func(e sources.TheographicEvent) []string { return e.PartOf })
	if f.entity.kind == event {
		f.one("part_of", larger, event)
	}

	people := claims(func(e sources.TheographicEvent) []string { return slices.Concat(e.Participants, e.Groups) })
	f.many("participant", people, person, group)

	if f.entity.kind == event {
		f.many("location", claims(func(e sources.TheographicEvent) []string { return e.Locations }), place)
		f.one("time_period", larger, period)
	}

	f.one("follows", claims(func(e sources.TheographicEvent) []string { return e.Predecessor }), f.entity.kind)

	switch {
	case len(f.entity.passage) > 0:
		f.add("verses", list(passages(f.records.versesIn(f.entity.passage)), quoted))
	case f.entity.kind == event:
		f.verses(events)
	}

	f.times(events)
}

func (f *facts) verses(events []sources.TheographicEvent) {
	var (
		ids  []string
		refs []sources.Ref
	)

	for _, e := range events {
		ids = appendNew(ids, e.Verses...)
	}

	for _, id := range ids {
		ref, err := sources.ParseOSIS(f.records.verses[id])
		if err != nil {
			f.undecidedf("verses", "%s has no verse %s, so it is left out", theographicSource, id)

			continue
		}

		refs = append(refs, ref)
	}

	if len(refs) > 0 {
		f.add("verses", list(passages(refs), quoted))
	}
}

// times writes an event's year, or its first and last if it lasted a year or
// more.
func (f *facts) times(events []sources.TheographicEvent) {
	type dates struct{ start, duration string }

	var given []dates

	for _, e := range events {
		if e.StartDate != "" {
			given = appendNew(given, dates{e.StartDate, e.Duration})
		}
	}

	if f.omitted("point_in_time") || f.omitted("start_time") || len(given) == 0 {
		f.settled["end_time"] = true

		return
	}

	if len(given) > 1 {
		f.undecidedf("start_time", "its %s records give different dates: choose []", theographicSource)

		return
	}

	start, ok := parseYear(given[0].start)
	if !ok {
		f.undecidedf("start_time", "cannot read the date %q", given[0].start)

		return
	}

	years, ok := wholeYears(given[0].duration)
	if !ok {
		f.undecidedf("end_time", "cannot read the duration %q", given[0].duration)

		return
	}

	if years == 0 {
		f.add("point_in_time", number(historical(start)))

		return
	}

	f.add("start_time", number(historical(start)))
	f.add("end_time", number(historical(start+years)))
}

// year writes the year the entity's records give, if they agree on it.
func (f *facts) year(property string, dates []string) {
	given := slices.DeleteFunc(appendNew(nil, dates...), func(date string) bool { return date == "" })

	if f.omitted(property) || len(given) == 0 {
		return
	}

	if len(given) > 1 {
		f.undecidedf(property, "its %s records give different dates: choose []", theographicSource)

		return
	}

	year, ok := parseYear(given[0])
	if !ok {
		f.undecidedf(property, "cannot read the date %q", given[0])

		return
	}

	f.add(property, number(historical(year)))
}

// omitted reports whether the decisions leave out a property that has only
// one source, which is the only choice such a property has.
func (f *facts) omitted(property string) bool {
	f.settled[property] = true

	choice, chosen := f.entity.Choose[property]
	if len(choice) > 0 {
		f.err = f.fail("chooses a value for %s: it can only be left out, with []", property)
	}

	return chosen
}

// one writes a property that holds one entity, if the sources agree on it.
func (f *facts) one(property string, claims []claim, kinds ...noteType) {
	entities, complete := f.resolve(property, claims, kinds)

	switch {
	case len(entities) > 1 && f.entity.Choose[property] != nil:
		f.err = f.fail("chooses %d values for %s, which holds one", len(entities), property)
	case len(entities) > 1:
		names := make([]string, 0, len(entities))
		for _, e := range entities {
			names = append(names, e.name)
		}

		f.undecidedf(property, "the sources give %s: choose one", strings.Join(names, " and "))
	case len(entities) == 1 && complete:
		f.add(property, quoted(noteLink(entities[0])))
		f.listOneSource(property, claims, entities)
	}
}

// many writes a property that can hold several entities.
func (f *facts) many(property string, claims []claim, kinds ...noteType) {
	entities, _ := f.resolve(property, claims, kinds)

	links := make([]string, 0, len(entities))
	for _, e := range entities {
		links = append(links, noteLink(e))
	}

	if len(links) > 0 {
		f.add(property, list(links, quoted))
		f.listOneSource(property, claims, entities)
	}
}

// listOneSource lists the relatives that only one source gives, if both have a
// record of the person.
func (f *facts) listOneSource(property string, claims []claim, relatives []*entity) {
	if !slices.Contains([]string{"father", "mother", "spouse", "sibling"}, property) ||
		len(f.entity.Theographic) == 0 || f.entity.TIPNR == "" {
		return
	}

	for _, relative := range relatives {
		var from []string

		for _, c := range claims {
			if f.decisions.find(c.id, person) == relative {
				from = appendNew(from, c.source)
			}
		}

		if len(from) == 1 {
			f.oneSource = append(f.oneSource, fmt.Sprintf("%s: %s: %s: %s", from[0], f.entity.name, property, relative.name))
		}
	}
}

func noteLink(e *entity) string {
	return "[[" + e.slug + "]]"
}

// resolve returns the entities the claims name, in the sources' order, or
// those the decisions choose among them. It leaves out, and reports, a claim
// on an entity no decision names and one its source is uncertain of; the
// result is false if it left out any.
func (f *facts) resolve(property string, claims []claim, kinds []noteType) ([]*entity, bool) {
	f.settled[property] = true

	mutual := property == "spouse" || property == "sibling"
	choice, chosen := f.entity.Choose[property]
	certain := map[*entity]bool{}
	named := make([]claim, 0, len(claims))
	complete := true

	var entities []*entity

	for _, c := range claims {
		target := f.decisions.find(c.id, kinds...)

		switch {
		case target == f.entity || f.decisions.everywhere[c.id] != "":
		case target != nil:
			entities = appendNew(entities, target)
			certain[target] = certain[target] || c.certain
		case f.decisions.find(c.id, event, period) != nil:
			// The event is part of, or follows, one of the other type, which
			// another property holds, or none does.
		default:
			named = appendNew(named, c)
		}
	}

	if chosen {
		for _, name := range choice {
			if !slices.ContainsFunc(entities, func(e *entity) bool { return e.name == name }) {
				f.err = f.fail("chooses %q for %s, which no source gives", name, property)
			}
		}

		entities = slices.DeleteFunc(entities, func(e *entity) bool { return !slices.Contains(choice, e.name) })
	} else {
		for _, c := range named {
			f.undecidedf(property, "%s gives %s, which no decision names", c.source, f.records.label(c.id))

			complete = false
		}
	}

	kept := entities[:0]

	for _, target := range entities {
		theirs, theyChose := target.Choose[property]
		theyChose = theyChose && mutual
		listed := slices.Contains(theirs, f.entity.name)

		switch {
		case theyChose && !listed && chosen:
			f.err = f.fail("chooses %q for %s, but %q does not choose it back", target.name, property, target.name)
		case theyChose && !listed:
		case !certain[target] && !chosen && !theyChose:
			f.undecidedf(property, "%s is uncertain of %s: choose it, or choose without it", tipnrSource, target.name)

			complete = false
		default:
			kept = append(kept, target)
		}
	}

	return kept, complete
}

// chronology labels the note's dates, if it has any: they all come from
// Theographic, which follows a traditional chronology.
func (f *facts) chronology() {
	if slices.ContainsFunc(f.properties, func(p property) bool { return vault.IsDate(p.name) }) {
		f.add("chronology", text("traditional"))
	}
}

// provenance writes the sources the note's facts came from, its certainty,
// and its IDs.
func (f *facts) provenance() {
	e := f.entity

	var from []string

	if len(e.Theographic) > 0 {
		from = append(from, theographicSource)
	}

	if f.geocoded {
		from = append(from, geocodingSource)
	}

	if e.TIPNR != "" || f.sameAsSource {
		from = append(from, tipnrSource)
	}

	if e.Wikipedia != "" {
		from = append(from, wikipediaSource)
	}

	if e.Wikidata != "" {
		from = append(from, wikidataSource)
	}

	f.add("sources", list(from, text))

	if e.Certainty != "" {
		f.add("certainty", text(e.Certainty))
	}

	if e.Wikidata != "" {
		f.add("wikidata", text(e.Wikidata))
	}

	if len(e.Theographic) > 0 {
		f.add("theographic_id", list(e.Theographic, text))
	}

	// The property table keeps tipnr_id to people and places.
	if e.TIPNR != "" && (e.kind == person || e.kind == place) {
		f.add("tipnr_id", text(e.TIPNR))
	}
}

// properName matches what can be an alias. The sources also list words that
// are not names, such as "south" for the Negeb, and names with notes of their
// own, such as "Bethel (of Palestine)".
var properName = regexp.MustCompile(`^\p{Lu}[\p{L}'’ -]*$`)

// names returns a note's aliases: its readable name, its name without the
// qualifier, then its other names in the sources. The readable name must be
// one the sources use, whatever its qualifier.
func (w *writer) names(e *entity) ([]string, error) {
	found := w.sourceNames(e)
	bare, _, _ := strings.Cut(e.name, " (")

	if !slices.ContainsFunc(found, func(name string) bool {
		unqualified, _, _ := strings.Cut(name, " (")

		return vault.Slug(unqualified) == vault.Slug(bare)
	}) {
		return nil, fmt.Errorf("%w: %s: no source calls %q that: they have %s", errDecision, e.chapter, e.name,
			strings.Join(appendNew(nil, found...), ", "))
	}

	aliases := appendNew([]string{e.name}, bare)

	for _, name := range found {
		if properName.MatchString(name) {
			aliases = appendNew(aliases, name)
		}
	}

	return aliases, nil
}

// sourceNames lists every name the sources use for an entity, repeats
// included: the Berean Standard Bible's words come last.
func (w *writer) sourceNames(e *entity) []string {
	var names []string

	add := func(lists ...string) {
		for _, s := range lists {
			for name := range strings.SplitSeq(s, ",") {
				if name = strings.TrimSpace(name); name != "" {
					names = append(names, name)
				}
			}
		}
	}

	// An event Theographic lacks is called what its article is.
	if e.Wikipedia != "" {
		names = append(names, e.Wikipedia)
	}

	switch e.kind {
	case person:
		for _, p := range pick(w.records.people, e.Theographic) {
			add(p.Name, p.DisplayTitle, p.AlsoCalled)
		}
	case place:
		for _, p := range pick(w.records.places, e.Theographic) {
			add(p.DisplayTitle, p.ESVName, p.KJVName, p.Aliases)

			for _, id := range p.OtherNames {
				add(w.records.places[id].ESVName)
			}
		}

		add(w.ancientName(e))
	case group:
		for _, g := range pick(w.records.groups, e.Theographic) {
			add(g.Name)
		}
	case event, period:
		// A title is one name, commas included.
		for _, record := range pick(w.records.events, e.Theographic) {
			names = append(names, record.Title)
		}
	}

	if t, ok := w.records.tipnr[e.TIPNR]; ok {
		if e.kind != group {
			name, _, _ := strings.Cut(t.ID, "@")
			add(strings.ReplaceAll(name, "_", " "))
		}

		for _, form := range t.Forms {
			// TIPNR lists a people under its place or ancestor.
			if (form.Significance == "Group") == (e.kind == group) {
				add(form.Name)
				add(form.OtherNames...)
			}
		}
	} else if e.TIPNR != "" {
		add(e.TIPNR) // a tribe
	}

	return append(names, e.texts...)
}

// ancientName returns OpenBible.info's name for a place, without the number
// that tells apart places sharing it, such as "Ai" for "Ai 1".
func (w *writer) ancientName(e *entity) string {
	return strings.TrimRight(w.records.ancient[e.OpenBible].Name, " 0123456789")
}
