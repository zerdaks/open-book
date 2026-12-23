package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

// Members returns everyone who is a member of the group, eldest first. The
// group is the name of its file, such as "hebrews".
func (n *Notes) Members(group string) []model.Link {
	var members []model.Link

	for name, person := range n.People {
		if slices.ContainsFunc(person.MemberOf, func(link model.Link) bool { return link.Note == group }) {
			members = append(members, model.Link{Note: name})
		}
	}

	return n.eldestFirst(members)
}

// Subgroups returns the groups that are part of the group, by file name.
func (n *Notes) Subgroups(group string) []model.Link {
	var subgroups []model.Link

	for name, other := range n.Groups {
		if other.PartOf.Note == group {
			subgroups = append(subgroups, model.Link{Note: name})
		}
	}

	slices.SortFunc(subgroups, func(a, b model.Link) int { return cmp.Compare(a.Note, b.Note) })

	return subgroups
}
