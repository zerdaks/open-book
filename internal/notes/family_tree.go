package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

type FamilyTree struct {
	Ancestors   []model.Link // earliest first
	Descendants []Descendant
}

type Descendant struct {
	Person   model.Link
	Children []Descendant
}

// FamilyTree needs notes that passed Check: it never finishes on a loop.
func (n *Notes) FamilyTree(person string) FamilyTree {
	return FamilyTree{
		Ancestors:   n.lineOfAncestors(person),
		Descendants: n.descendants(person, map[string]bool{}),
	}
}

// lineOfAncestors goes through each father, or the mother if there is none.
func (n *Notes) lineOfAncestors(person string) []model.Link {
	var line []model.Link

	child := n.People[person]
	for {
		parent := cmp.Or(child.Father, child.Mother)
		if parent.Note == "" {
			break
		}

		line = append(line, parent)
		child = n.People[parent.Note]
	}

	slices.Reverse(line)

	return line
}

// descendants gives someone reached twice their children only the first time.
func (n *Notes) descendants(person string, seen map[string]bool) []Descendant {
	children := n.Children(person)
	descendants := make([]Descendant, 0, len(children))

	for _, child := range children {
		descendant := Descendant{Person: child}

		if !seen[child.Note] {
			seen[child.Note] = true
			descendant.Children = n.descendants(child.Note, seen)
		}

		descendants = append(descendants, descendant)
	}

	return descendants
}
