// Package pages works out what each page of the site shows.
package pages

import (
	"fmt"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/notes"
)

// Home is what the home page shows.
type Home struct {
	Books  []Book `json:"books"`
	Counts Counts `json:"counts"`
}

// Book is a book that has chapters.
type Book struct {
	Name     string    `json:"name"`
	Chapters []Chapter `json:"chapters"`
}

type Chapter struct {
	Number int    `json:"number"`
	Href   string `json:"href"` // "/bible/genesis/11/"
}

// Counts is how many notes there are of each type.
type Counts struct {
	People  int `json:"people"`
	Places  int `json:"places"`
	Groups  int `json:"groups"`
	Events  int `json:"events"`
	Periods int `json:"periods"`
}

func NewHome(all *notes.Notes) Home {
	return Home{
		Books: books(all),
		Counts: Counts{
			People:  len(all.People),
			Places:  len(all.Places),
			Groups:  len(all.Groups),
			Events:  len(all.Events),
			Periods: len(all.Periods),
		},
	}
}

// books lists the books that have chapters, in Bible order.
func books(all *notes.Notes) []Book {
	list := []Book{} // not nil, which JSON writes as null

	for _, book := range bible.Books {
		if chapters := chapters(all, book); len(chapters) > 0 {
			list = append(list, Book{Name: book.Name, Chapters: chapters})
		}
	}

	return list
}

func chapters(all *notes.Notes, book bible.Book) []Chapter {
	var list []Chapter

	for number := 1; number <= book.Chapters; number++ {
		name := bible.Chapter{Book: book, Number: number}.String()

		if _, ok := all.Chapters[name]; ok {
			list = append(list, Chapter{Number: number, Href: fmt.Sprintf("/bible/%s/%d/", book.Slug(), number)})
		}
	}

	return list
}
