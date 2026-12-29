package pages

import "github.com/zerdaks/open-book/internal/notes"

type FamilyTree struct {
	Ancestors   []Link       `json:"ancestors"` // earliest first
	Descendants []Descendant `json:"descendants"`
}

type Descendant struct {
	Link

	Children []Descendant `json:"children"`
}

func newFamilyTree(all *notes.Notes, file string) FamilyTree {
	tree := all.FamilyTree(file)

	return FamilyTree{
		Ancestors:   newAncestors(all, tree.Ancestors),
		Descendants: newDescendants(all, file, tree.Descendants),
	}
}

func newAncestors(all *notes.Notes, list []notes.Ancestor) []Link {
	made := make([]Link, 0, len(list)) // not nil

	for _, ancestor := range list {
		link := linkToPerson(all, ancestor.Person)
		link.Uncertain = ancestor.Uncertain
		made = append(made, link)
	}

	return made
}

func newDescendants(all *notes.Notes, parent string, list []notes.Descendant) []Descendant {
	made := make([]Descendant, 0, len(list)) // not nil

	for _, descendant := range list {
		made = append(made, Descendant{
			Link:     linkToChild(all, parent, descendant.Person),
			Children: newDescendants(all, descendant.Person.Note, descendant.Children),
		})
	}

	return made
}
