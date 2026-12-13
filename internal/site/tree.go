package site

import (
	"fmt"
	"slices"

	"github.com/zerdaks/open-book/internal/vault"
)

// tree writes a person's family tree in the form scripts/tree.ts folds: a
// numbered list of ancestors, earliest first, ending with the person, then a
// nested list of descendants. It is empty for a person with neither.
func (s site) tree(n vault.Note) []string {
	ancestors := s.ancestors(n)
	descendants := s.descendants(n.Name, "", map[string]bool{n.Name: true})

	if len(ancestors) == 0 && len(descendants) == 0 {
		return nil
	}

	lines := make([]string, 0, len(ancestors)+len(descendants)+2)
	for i, name := range ancestors {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, s.link(name, "", s.readable(name))))
	}

	lines = append(lines, fmt.Sprintf("%d. **%s**", len(ancestors)+1, escape(title(n))))

	if len(descendants) > 0 {
		lines = append(append(lines, ""), descendants...)
	}

	return lines
}

// ancestors returns a person's line through each father, or the mother where
// no father is recorded, earliest first.
func (s site) ancestors(n vault.Note) []string {
	var line []string

	for {
		parents := append(linked(n, "father"), linked(n, "mother")...)
		// A name met before would go round for ever.
		if len(parents) == 0 || slices.Contains(line, parents[0]) {
			break
		}

		line = append(line, parents[0])
		n = s.byName[parents[0]]
	}

	slices.Reverse(line)

	return line
}

// descendants writes a person's children, each with their own below. A person
// reached twice, such as through both parents, has theirs the first time only.
func (s site) descendants(name, indent string, seen map[string]bool) []string {
	var lines []string

	for _, child := range s.graph.Children(name) {
		lines = append(lines, indent+"- "+s.link(child, "", s.readable(child)))

		if !seen[child] {
			seen[child] = true
			lines = append(lines, s.descendants(child, indent+"  ", seen)...)
		}
	}

	return lines
}
