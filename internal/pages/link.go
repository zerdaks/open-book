package pages

import (
	"strings"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

type Link struct {
	Name      string `json:"name"`
	Href      string `json:"href,omitempty"`      // empty if it has no note yet
	Uncertain bool   `json:"uncertain,omitempty"` // only on a person's page
}

func linkToPerson(all *notes.Notes, link model.Link) Link {
	if person, ok := all.Person(link); ok {
		return Link{Name: person.Aliases.Name(), Href: "/people/" + link.Note + "/"}
	}

	return Link{Name: link.Text}
}

func linkToPlace(all *notes.Notes, link model.Link) Link {
	if place, ok := all.Place(link); ok {
		return Link{Name: place.Aliases.Name(), Href: "/places/" + link.Note + "/"}
	}

	return Link{Name: link.Text}
}

func linkToGroup(all *notes.Notes, link model.Link) Link {
	if group, ok := all.Group(link); ok {
		return Link{Name: group.Aliases.Name(), Href: "/groups/" + link.Note + "/"}
	}

	return Link{Name: link.Text}
}

func linkToEvent(all *notes.Notes, link model.Link) Link {
	if event, ok := all.Event(link); ok {
		return Link{Name: event.Aliases.Name(), Href: "/events/" + link.Note + "/"}
	}

	return Link{Name: link.Text}
}

func linkToPeriod(all *notes.Notes, link model.Link) Link {
	if period, ok := all.Period(link); ok {
		return Link{Name: period.Aliases.Name(), Href: "/periods/" + link.Note + "/"}
	}

	return Link{Name: link.Text}
}

func linkToClaim(all *notes.Notes, link model.Link) Link {
	if claim, ok := all.Claim(link); ok {
		return Link{Name: claim.Aliases.Name(), Href: "/claims/" + link.Note + "/"}
	}

	return Link{Name: link.Text}
}

func linkToParticipant(all *notes.Notes, link model.Link) Link {
	if _, ok := all.Person(link); ok {
		return linkToPerson(all, link)
	}

	if _, ok := all.Group(link); ok {
		return linkToGroup(all, link)
	}

	return Link{Name: link.Text}
}

// linkToVerse has no address if the chapter is not in the vault.
func linkToVerse(all *notes.Notes, verse model.Link) Link {
	if _, ok := all.Chapter(verse); ok {
		return Link{Name: verse.Text, Href: ChapterHref(verse.Note) + "#" + verse.Verse}
	}

	return Link{Name: verse.Text}
}

// ChapterHref returns "/bible/genesis/11/" for "genesis-11".
func ChapterHref(note string) string {
	hyphen := strings.LastIndex(note, "-")

	return "/bible/" + note[:hyphen] + "/" + note[hyphen+1:] + "/"
}

// linkTo is a function such as linkToPerson.
type linkTo func(*notes.Notes, model.Link) Link

// maybeLink returns nil if the note does not have the link.
func maybeLink(all *notes.Notes, link model.Link, to linkTo) *Link {
	if link.Note == "" {
		return nil
	}

	made := to(all, link)

	return &made
}

func links(all *notes.Notes, list []model.Link, to linkTo) []Link {
	made := make([]Link, 0, len(list)) // not nil, which JSON writes as null

	for _, link := range list {
		made = append(made, to(all, link))
	}

	return made
}
