package legacywrite

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/library"
)

// The sources' names, as CREDITS.md writes them.
const (
	theographicSource = "Theographic Bible Metadata"
	geocodingSource   = "OpenBible.info Bible Geocoding"
	tipnrSource       = "TIPNR"
	wikidataSource    = "Wikidata"
	wikipediaSource   = "Wikipedia"
	bsbSource         = "Berean Standard Bible"
)

// records looks up the sources' records by ID.
type records struct {
	lib *library.Library

	people  map[string]library.TheographicPerson
	groups  map[string]library.TheographicGroup
	places  map[string]library.TheographicPlace
	events  map[string]library.TheographicEvent
	verses  map[string]string // each Theographic verse's reference
	bsb     map[library.Ref]bool
	tipnr   map[string]library.TIPNREntity
	ancient map[string]library.AncientPlace
	tribes  map[string]bool
	// names indexes TIPNR's entities by name, to find a name another entity
	// shares.
	names library.TIPNRNames
	// mentioned holds the IDs another record names, such as a relative or
	// a location, which may have no record of their own.
	mentioned map[string]bool
}

func newRecords(lib *library.Library) records {
	r := records{
		lib:     lib,
		people:  index(lib.TheographicPeople, func(p library.TheographicPerson) string { return p.ID }),
		groups:  index(lib.TheographicGroups, func(g library.TheographicGroup) string { return g.ID }),
		places:  index(lib.TheographicPlaces, func(p library.TheographicPlace) string { return p.ID }),
		events:  index(lib.TheographicEvents, func(e library.TheographicEvent) string { return e.ID }),
		tipnr:   index(lib.TIPNR, func(e library.TIPNREntity) string { return e.ID }),
		ancient: index(lib.AncientPlaces, func(p library.AncientPlace) string { return p.ID }),
		verses:  make(map[string]string, len(lib.TheographicVerses)),
		bsb:     make(map[library.Ref]bool, len(lib.Verses)),
		tribes:  map[string]bool{},
		names:   library.IndexTIPNRNames(lib.TIPNR),

		mentioned: map[string]bool{},
	}

	mention := func(lists ...[]string) {
		for _, ids := range lists {
			for _, id := range ids {
				r.mentioned[id] = true
			}
		}
	}

	for _, p := range lib.TheographicPeople {
		mention(p.BirthPlace, p.DeathPlace, p.Father, p.Mother, p.Partners, p.Siblings,
			p.HalfSiblingsSameFather, p.HalfSiblingsSameMother, p.MemberOf)
	}

	for _, p := range lib.TheographicPlaces {
		mention(p.PartOf)
	}

	for _, e := range lib.TheographicEvents {
		mention(e.Participants, e.Groups, e.Locations, e.PartOf, e.Predecessor)
	}

	for _, g := range lib.TheographicGroups {
		mention(g.Members, g.PartOf)
	}

	for _, e := range lib.TIPNR {
		for _, relations := range [][]library.Relation{e.Fathers, e.Mothers, e.Siblings, e.Partners, e.Offspring} {
			for _, rel := range relations {
				r.mentioned[rel.ID] = true
			}
		}
	}

	for _, v := range lib.Verses {
		r.bsb[v.Ref] = true
	}

	for _, v := range lib.TheographicVerses {
		r.verses[v.ID] = v.OSIS
		mention(v.People, v.Places, v.Events)
	}

	for _, e := range lib.TIPNR {
		if tribe, _ := tribeOf(e); tribe != "" {
			r.tribes[tribe] = true
		}
	}

	return r
}

func index[T any](list []T, id func(T) string) map[string]T {
	m := make(map[string]T, len(list))
	for _, item := range list {
		m[id(item)] = item
	}

	return m
}

// versesIn lists every verse of the Berean Standard Bible within the ranges.
func (r records) versesIn(ranges []verseRange) []library.Ref {
	var refs []library.Ref

	position := func(ref library.Ref) int { return ref.Chapter*1000 + ref.Verse }

	for _, v := range r.lib.Verses {
		if slices.ContainsFunc(ranges, func(s verseRange) bool {
			return v.Ref.Book == s.from.Book && position(s.from) <= position(v.Ref) && position(v.Ref) <= position(s.to)
		}) {
			refs = append(refs, v.Ref)
		}
	}

	return refs
}

// pick returns the records with the IDs, in their order.
func pick[T any](records map[string]T, ids []string) []T {
	picked := make([]T, 0, len(ids))

	for _, id := range ids {
		if record, ok := records[id]; ok {
			picked = append(picked, record)
		}
	}

	return picked
}

// check returns an error if an entity has an ID its sources do not.
func (r records) check(e *entity) error {
	fail := func(source, id string) error {
		return fmt.Errorf("%w: %s: %q: %s has no %s %s", errDecision, e.chapter, e.name, source, e.kind, id)
	}

	for _, id := range e.Theographic {
		var ok bool

		switch e.kind {
		case person:
			_, ok = r.people[id]
		case place:
			_, ok = r.places[id]
		case group:
			_, ok = r.groups[id]
		case event, period:
			_, ok = r.events[id]
		}

		if !ok {
			return fail(theographicSource, id)
		}
	}

	if e.TIPNR != "" {
		record, ok := r.tipnr[e.TIPNR]

		switch e.kind {
		case person, place:
			// "place+person" records are both.
			ok = ok && strings.Contains(record.Kind, string(e.kind))
		case group:
			ok = ok || r.tribes[e.TIPNR]
		default:
		}

		if !ok {
			return fail(tipnrSource, e.TIPNR)
		}
	}

	for _, span := range e.passage {
		for _, ref := range []library.Ref{span.from, span.to} {
			if !r.bsb[ref] {
				return fmt.Errorf("%w: %s: %q: the %s has no verse %s", errDecision, e.chapter, e.name, bsbSource, ref)
			}
		}
	}

	if _, ok := r.ancient[e.OpenBible]; e.OpenBible != "" && !ok {
		return fail(geocodingSource, e.OpenBible)
	}

	return r.checkSharedName(e)
}

// checkSharedName fails if a person, place or group has no qualifier though
// TIPNR gives its name to another entity anywhere in the Bible, so that a
// shared name is qualified on its first import and no note is renamed later.
func (r records) checkSharedName(e *entity) error {
	if e.TIPNR == "" || strings.Contains(e.name, " (") || (e.kind != person && e.kind != place && e.kind != group) {
		return nil
	}

	others := r.names.Others(e.name, e.TIPNR)
	if len(others) == 0 {
		return nil
	}

	ids := make([]string, 0, len(others))
	for _, o := range others {
		ids = append(ids, o.ID)
	}

	return fmt.Errorf("%w: %s: %q needs a qualifier: TIPNR also gives the name to %s",
		errDecision, e.chapter, e.name, strings.Join(ids, ", "))
}

// has reports whether a Theographic record, TIPNR entity or tribe, or
// OpenBible place has the ID, or another record names it: the IDs a skip can
// name.
func (r records) has(id string) bool {
	_, person := r.people[id]
	_, place := r.places[id]
	_, group := r.groups[id]
	_, event := r.events[id]
	_, name := r.tipnr[id]
	_, ancient := r.ancient[id]

	return person || place || group || event || name || ancient || r.tribes[id] || r.mentioned[id]
}

// label names a source's ID in a message, such as "terah_2841 (recXBYSWubfkpqNQm)".
func (r records) label(id string) string {
	name := ""

	if p, ok := r.people[id]; ok {
		name = p.Lookup
	} else if p, ok := r.places[id]; ok {
		name = p.Lookup
	} else if e, ok := r.events[id]; ok {
		name = e.Title
	} else if g, ok := r.groups[id]; ok {
		name = g.Name
	} else if a, ok := r.ancient[id]; ok {
		name = a.Name
	}

	if name == "" {
		return id
	}

	return fmt.Sprintf("%s (%s)", name, id)
}

// tribeOf returns the tribe or nation TIPNR gives a person, without its marks,
// and whether TIPNR is certain of it.
func tribeOf(e library.TIPNREntity) (string, bool) {
	tribe := strings.TrimSpace(strings.TrimPrefix(e.Tribe, ">"))
	plain, _, uncertain := strings.Cut(tribe, "(?)")

	return strings.TrimSpace(plain), !uncertain
}

// claim is one source saying that a property holds another entity.
type claim struct {
	source, id string
	// certain is false if the source marks the claim as uncertain.
	certain bool
}

// claimsOf reads one property from each of an entity's Theographic records.
func claimsOf[T any](records []T, property func(T) []string) []claim {
	ids := make([][]string, 0, len(records))
	for _, record := range records {
		ids = append(ids, property(record))
	}

	return theographicClaims(ids...)
}

func theographicClaims(ids ...[]string) []claim {
	var claims []claim

	for _, list := range ids {
		for _, id := range list {
			claims = append(claims, claim{source: theographicSource, id: id, certain: true})
		}
	}

	return claims
}

// tipnrClaims reads TIPNR's relations, except those it marks as an ancestor,
// a founder, or a group's descent: they are not the relation itself.
func tipnrClaims(relations []library.Relation) []claim {
	var claims []claim

	for _, r := range relations {
		if !strings.ContainsAny(r.Marks, "adf") {
			claims = append(claims, claim{source: tipnrSource, id: r.ID, certain: !strings.Contains(r.Marks, "?")})
		}
	}

	return claims
}

// spouses and siblings read a relation that holds both ways, so they also
// read it from the other person's record.

func (r records) spouses(e *entity) []claim {
	return r.mutual(e,
		func(p library.TheographicPerson) [][]string { return [][]string{p.Partners} },
		func(t library.TIPNREntity) []library.Relation { return t.Partners })
}

func (r records) siblings(e *entity) []claim {
	return r.mutual(e,
		func(p library.TheographicPerson) [][]string {
			return [][]string{p.Siblings, p.HalfSiblingsSameFather, p.HalfSiblingsSameMother}
		},
		func(t library.TIPNREntity) []library.Relation { return t.Siblings })
}

func (r records) mutual(e *entity, theographic func(library.TheographicPerson) [][]string,
	tipnr func(library.TIPNREntity) []library.Relation,
) []claim {
	var claims []claim

	for _, p := range pick(r.people, e.Theographic) {
		claims = append(claims, theographicClaims(theographic(p)...)...)
	}

	claims = append(claims, tipnrClaims(tipnr(r.tipnr[e.TIPNR]))...)

	for _, p := range r.lib.TheographicPeople {
		for _, c := range theographicClaims(theographic(p)...) {
			if slices.Contains(e.Theographic, c.id) {
				c.id = p.ID
				claims = append(claims, c)
			}
		}
	}

	for _, t := range r.lib.TIPNR {
		for _, c := range tipnrClaims(tipnr(t)) {
			if c.id == e.TIPNR {
				c.id = t.ID
				claims = append(claims, c)
			}
		}
	}

	return claims
}
