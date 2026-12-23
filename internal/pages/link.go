package pages

import (
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

type Link struct {
	Name string `json:"name"`
	Href string `json:"href,omitempty"` // empty if it has no note yet
}

func linkToPerson(all *notes.Notes, link model.Link) Link {
	if person, ok := all.Person(link); ok {
		return Link{person.Aliases.Name(), "/people/" + link.Note + "/"}
	}

	return Link{Name: nameFromLink(link)}
}

func linkToPlace(all *notes.Notes, link model.Link) Link {
	if place, ok := all.Place(link); ok {
		return Link{place.Aliases.Name(), "/places/" + link.Note + "/"}
	}

	return Link{Name: nameFromLink(link)}
}

func linkToGroup(all *notes.Notes, link model.Link) Link {
	if group, ok := all.Group(link); ok {
		return Link{group.Aliases.Name(), "/groups/" + link.Note + "/"}
	}

	return Link{Name: nameFromLink(link)}
}

func linkToEvent(all *notes.Notes, link model.Link) Link {
	if event, ok := all.Event(link); ok {
		return Link{event.Aliases.Name(), "/events/" + link.Note + "/"}
	}

	return Link{Name: nameFromLink(link)}
}

func linkToPeriod(all *notes.Notes, link model.Link) Link {
	if period, ok := all.Period(link); ok {
		return Link{period.Aliases.Name(), "/periods/" + link.Note + "/"}
	}

	return Link{Name: nameFromLink(link)}
}

func linkToParticipant(all *notes.Notes, link model.Link) Link {
	if _, ok := all.Person(link); ok {
		return linkToPerson(all, link)
	}

	if _, ok := all.Group(link); ok {
		return linkToGroup(all, link)
	}

	return Link{Name: nameFromLink(link)}
}

// linkToVerse has no address if the chapter is not in the vault.
func linkToVerse(all *notes.Notes, verse model.Link) Link {
	if _, ok := all.Chapter(verse); ok {
		return Link{verse.Text, chapterHref(verse.Note) + "#" + verse.Verse}
	}

	return Link{Name: verse.Text}
}

func linksToVerses(verses []model.Link) []Link {
	made := make([]Link, 0, len(verses))

	for _, verse := range verses {
		made = append(made, Link{verse.Text, chapterHref(verse.Note) + "#" + verse.Verse})
	}

	return made
}

// chapterHref returns "/bible/genesis/11/" for "genesis-11".
func chapterHref(note string) string {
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

// nameFromLink makes a name for a link with no note, such as "Birth of Shem"
// from "birth-of-shem".
func nameFromLink(link model.Link) string {
	lowercase := []string{"of", "in", "and", "the", "to", "son", "daughter", "city"}
	words := strings.Split(link.Note, "-")

	for i, word := range words {
		if word != "" && (i == 0 || !slices.Contains(lowercase, word)) {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}
