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
