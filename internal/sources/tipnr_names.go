package sources

import "strings"

// UnifiedName returns the name of a TIPNR unique name: the part before "@",
// after any "|", such as "Abraham" for "Abram|Abraham@Gen.11.26-1Pe".
func UnifiedName(id string) string {
	name, _, _ := strings.Cut(id, "@")
	if _, unified, ok := strings.Cut(name, "|"); ok {
		return unified
	}

	return name
}

// TIPNRNames indexes TIPNR's entities by unified name, whatever their kind, so
// that a place and a person called Canaan share one entry.
type TIPNRNames map[string][]TIPNREntity

// IndexTIPNRNames indexes entities by unified name, in their order.
func IndexTIPNRNames(entities []TIPNREntity) TIPNRNames {
	names := TIPNRNames{}

	for _, e := range entities {
		name := UnifiedName(e.ID)
		names[name] = append(names[name], e)
	}

	return names
}

// Others returns the entities named name other than the one whose unique name
// is id, which may be empty.
func (n TIPNRNames) Others(name, id string) []TIPNREntity {
	var others []TIPNREntity

	for _, e := range n[name] {
		if e.ID != id {
			others = append(others, e)
		}
	}

	return others
}

// TIPNRIDs finds TIPNR's unique name for a name another source links to.
type TIPNRIDs struct {
	ids    map[string]bool
	starts map[string][]string
}

// IndexTIPNRIDs indexes entities by unique name, and by its start: the unified
// name and the first verse, without the hyphen and last book TIPNR adds when
// the entity occurs again, such as "Haran@Gen.11.31" for "Haran@Gen.11.31-Act".
func IndexTIPNRIDs(entities []TIPNREntity) TIPNRIDs {
	index := TIPNRIDs{ids: map[string]bool{}, starts: map[string][]string{}}

	for _, e := range entities {
		index.ids[e.ID] = true
		start := idStart(e.ID)
		index.starts[start] = append(index.starts[start], e.ID)
	}

	return index
}

// Match returns the unique name equal to linked, or else the one unique name
// whose start equals linked's. It reports false if none or several do.
func (i TIPNRIDs) Match(linked string) (string, bool) {
	if i.ids[linked] {
		return linked, true
	}

	if ids := i.starts[idStart(linked)]; len(ids) == 1 {
		return ids[0], true
	}

	return "", false
}

// idStart returns a unique name's unified name and first verse.
func idStart(id string) string {
	_, ref, _ := strings.Cut(id, "@")
	first, _, _ := strings.Cut(ref, "-")

	return UnifiedName(id) + "@" + first
}
