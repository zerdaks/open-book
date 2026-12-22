package notes

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

var errVerseLink = errors.New("link to a verse that does not exist")

// Check returns the first rule that the notes break between them.
func (n *Notes) Check() error {
	rules := []func() error{
		n.verseLinksAreReal,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// verseLinksAreReal allows a link to a chapter that has no note yet.
func (n *Notes) verseLinksAreReal() error {
	links := n.verseLinks()

	for _, name := range slices.Sorted(maps.Keys(links)) {
		for _, link := range links[name] {
			chapter, ok := n.Chapters[link.Note]
			if !ok && isChapter(link.Note) {
				continue
			}

			if !slices.ContainsFunc(chapter.Text.Verses, func(v model.Verse) bool { return v.ID == link.Verse }) {
				return fmt.Errorf("%s: %w: %q", name, errVerseLink, link.Note+"#^"+link.Verse)
			}
		}
	}

	return nil
}

// verseLinks returns each note's links to verses.
func (n *Notes) verseLinks() map[string][]model.Link {
	links := map[string][]model.Link{}

	for name, chapter := range n.Chapters {
		for _, link := range chapter.Text.Links() {
			if link.Verse != "" {
				links[name] = append(links[name], link)
			}
		}
	}

	for name, event := range n.Events {
		for _, verse := range event.Verses {
			links[name] = append(links[name], readProperty(verse))
		}
	}

	for name, border := range n.Borders {
		for _, verse := range border.Verses {
			links[name] = append(links[name], readProperty(verse))
		}
	}

	return links
}
