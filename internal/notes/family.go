package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

// Siblings returns the siblings on a person's note, eldest first. The person is
// the name of their file, such as "abraham".
func (n *Notes) Siblings(person string) []model.Link {
	return n.eldestFirst(n.People[person].Sibling)
}

// Children returns everyone whose father or mother is the person, eldest first.
func (n *Notes) Children(person string) []model.Link {
	var children []model.Link

	for name, child := range n.People {
		if child.Father.Note == person || child.Mother.Note == person {
			children = append(children, model.Link{Note: name})
		}
	}

	return n.eldestFirst(children)
}

// eldestFirst returns the people in order: those with a date of birth, those
// without one, then those with no note yet.
func (n *Notes) eldestFirst(people []model.Link) []model.Link {
	group := func(link model.Link) int {
		person, ok := n.Person(link)

		switch {
		case !ok:
			return 2
		case person.DateOfBirth == 0:
			return 1
		default:
			return 0
		}
	}

	sorted := slices.Clone(people)

	slices.SortFunc(sorted, func(a, b model.Link) int {
		return cmp.Or(
			cmp.Compare(group(a), group(b)),
			cmp.Compare(n.People[a.Note].DateOfBirth, n.People[b.Note].DateOfBirth),
			cmp.Compare(a.Note, b.Note),
		)
	})

	return sorted
}
