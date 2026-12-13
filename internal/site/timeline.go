package site

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/vault"
)

// nearby is how many events or periods a timeline shows on each side of its own.
const nearby = 3

// timeline writes an event among the events around it, or a period among the
// periods, in order. It is empty when there are no others.
func (s site) timeline(n vault.Note) []string {
	noteType, _ := n.Properties["instance_of"].(string)
	names := s.graph.Timeline(noteType)

	at := slices.Index(names, n.Name)
	if at < 0 || len(names) == 1 {
		return nil
	}

	names = names[max(0, at-nearby):min(len(names), at+nearby+1)]
	items := make([]string, 0, len(names))
	dated := false

	for i, name := range names {
		item := s.link(name, "", s.readable(name))
		if name == n.Name {
			item = "**" + escape(title(n)) + "**"
		}

		if date := when(s.byName[name]); date != "" {
			item = "_" + date + "_ " + item
			dated = true
		}

		items = append(items, fmt.Sprintf("%d. %s", i+1, item))
	}

	if dated {
		return []string{"Traditional chronology", "", strings.Join(items, "\n")}
	}

	return items
}

// when returns the date of an event, or the dates of a period, such as
// "1996 BC to 1821 BC". It is empty for one with no date.
func when(n vault.Note) string {
	if at, ok := n.Properties["point_in_time"].(int); ok {
		return year(at)
	}

	start, ok := n.Properties["start_time"].(int)
	if !ok {
		return ""
	}

	if end, ok := n.Properties["end_time"].(int); ok {
		return year(start) + " to " + year(end)
	}

	return year(start)
}
