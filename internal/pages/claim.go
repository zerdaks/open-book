package pages

import (
	"strings"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Claim is what a claim's page shows.
type Claim struct {
	Name        string      `json:"name"`
	OtherNames  []string    `json:"other_names"`
	Work        string      `json:"work"` // "City of God 16.4, Augustine of Hippo"
	Tags        []string    `json:"tags"` // the work's, such as "tradition/christian"
	Verses      []Link      `json:"verses"`
	Explanation string      `json:"explanation"` // in our words, not the work's
	Passage     []VersePart `json:"passage"`
	DescribedAt []Link      `json:"described_at"`       // on other sites
	Wikidata    string      `json:"wikidata,omitempty"` // the work's
	Sources     []Link      `json:"sources"`            // on other sites
}

// NewClaim takes the name of a claim's file, such as
// "city-of-god-16-4-babylon-means-confusion", which must be in all.Claims.
func NewClaim(all *notes.Notes, file string) Claim {
	claim := all.Claims[file]
	work := all.Works[claim.StatedIn.Note]

	place := claim.StatedIn.Text + " " + claim.SectionVerseParagraphOrClause
	if work.Author != "" {
		place += ", " + work.Author
	}

	return Claim{
		Name:        claim.Aliases.Name(),
		OtherNames:  claim.Aliases.OtherNames(),
		Work:        place,
		Tags:        work.Tags,
		Verses:      links(all, claim.MainSubject, linkToVerse),
		Explanation: claim.Explanation,
		Passage:     verseParts(all, model.Verse{Text: claim.Text}),
		DescribedAt: siteLinks(claim.DescribedAtURL),
		Wikidata:    work.Wikidata,
		Sources:     siteLinks(work.Sources),
	}
}

// siteLinks reads links such as "[Project Gutenberg](https://www.gutenberg.org/ebooks/45305)".
func siteLinks(list []string) []Link {
	made := make([]Link, 0, len(list)) // not nil

	for _, link := range list {
		name, href, _ := strings.Cut(link, "](")
		made = append(made, Link{Name: strings.TrimPrefix(name, "["), Href: strings.TrimSuffix(href, ")")})
	}

	return made
}
