package legacywrite

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/library"
)

// placeIDs are the IDs of a place that the sources' links can give.
type placeIDs struct{ OpenBible, TIPNR, Wikidata string }

// linkPlaces fills each place's openbible, tipnr and wikidata from the
// sources' links where its decision leaves them out: Theographic links to
// OpenBible.info, and OpenBible.info to TIPNR and Wikidata.
func (w *writer) linkPlaces() {
	tipnrIDs := library.IndexTIPNRIDs(w.records.lib.TIPNR)

	for _, e := range w.decisions.entities {
		if e.kind != place {
			continue
		}

		var openBible []string

		for _, p := range pick(w.records.places, e.Theographic) {
			if _, ok := w.records.ancient[p.OpenBibleID()]; ok {
				openBible = appendNew(openBible, p.OpenBibleID())
			}
		}

		e.OpenBible = w.settle(e, "openbible", e.given.OpenBible, openBible)
		ancient := w.records.ancient[e.OpenBible]

		var tipnr []string

		for _, name := range ancient.TIPNR {
			if id, ok := tipnrIDs.Match(name); ok && strings.Contains(w.records.tipnr[id].Kind, string(place)) {
				tipnr = appendNew(tipnr, id)
			}
		}

		e.TIPNR = w.settle(e, "tipnr_id", e.given.TIPNR, tipnr)
		e.Wikidata = w.settle(e, "wikidata", e.given.Wikidata, appendNew(nil, ancient.Wikidata...))
	}
}

// settle returns the decided ID, or else the one the links give.
func (w *writer) settle(e *entity, field, decided string, linked []string) string {
	report := func(list *[]string, format string, args ...any) {
		if e.chapter == w.brief.Slug {
			*list = appendNew(*list, fmt.Sprintf("%s: %s: %s", e.name, field, fmt.Sprintf(format, args...)))
		}
	}

	switch {
	case decided != "" && len(linked) == 1 && linked[0] == decided:
		report(&w.linked, "%s is linked already: remove it", decided)
	case decided != "" && len(linked) > 0 && !slices.Contains(linked, decided):
		report(&w.linked, "%s overrides the linked %s", decided, strings.Join(linked, " and "))
	case decided != "":
	case len(linked) == 1:
		return linked[0]
	case len(linked) > 1:
		report(&w.undecided, "the links give %s: choose one", strings.Join(linked, " and "))
	}

	return decided
}
