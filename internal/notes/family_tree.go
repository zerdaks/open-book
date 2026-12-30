package notes

import (
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

type FamilyTree struct {
	Ancestors   []Ancestor // earliest first
	Descendants []Descendant
}

type Ancestor struct {
	Person    model.Link
	Uncertain bool // as the parent of the next in the line
}

type Descendant struct {
	Person   model.Link
	Children []Descendant
}

func (n *Notes) FamilyTree(person string) FamilyTree {
	return FamilyTree{
		Ancestors:   n.lineOfAncestors(person),
		Descendants: n.descendants(person, map[string]bool{}),
	}
}

// lineOfAncestors goes back from the person, since each child's note says if the parent is
// uncertain.
func (n *Notes) lineOfAncestors(person string) []Ancestor {
	var line []Ancestor

	child := n.People[person]
	for _, parent := range slices.Backward(n.Relations.Notes[person].Ancestors) {
		line = append(line, Ancestor{Person: parent, Uncertain: child.IsUncertain(parent)})
		child = n.People[parent.Note]
	}

	slices.Reverse(line)

	return line
}

// descendants gives someone reached twice their children only the first time.
func (n *Notes) descendants(person string, seen map[string]bool) []Descendant {
	children := n.Relations.Notes[person].Children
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
