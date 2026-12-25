package write

import "github.com/zerdaks/open-book/internal/library"

// BSB is the Berean Standard Bible's name, as a note's sources give it.
const BSB = bsbSource

// FrontMatter builds the front matter of a note that another package writes,
// in the order its properties are added and in the form this package writes
// its own notes: links in double quotes, text plain.
type FrontMatter struct {
	properties []property
}

// Text adds one text.
func (f *FrontMatter) Text(name, value string) {
	f.properties = append(f.properties, property{name, text(value)})
}

// Texts adds a list of text.
func (f *FrontMatter) Texts(name string, values ...string) {
	f.properties = append(f.properties, property{name, list(values, text)})
}

// Link adds one link.
func (f *FrontMatter) Link(name, link string) {
	f.properties = append(f.properties, property{name, quoted(link)})
}

// Links adds a list of links.
func (f *FrontMatter) Links(name string, links ...string) {
	f.properties = append(f.properties, property{name, list(links, quoted)})
}

// Number adds a whole number.
func (f *FrontMatter) Number(name string, n int) {
	f.properties = append(f.properties, property{name, number(n)})
}

// Note writes the note: the front matter, then the body.
func (f *FrontMatter) Note(body string) (string, error) {
	return note(f.properties, body)
}

// Passages links each run of consecutive verses, in canonical order, such as
// "[[genesis-10#^v19|Genesis 10:19–20]]".
func Passages(refs []library.Ref) []string {
	return passages(refs)
}
