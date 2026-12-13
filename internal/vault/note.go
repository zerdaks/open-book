package vault

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"go.abhg.dev/goldmark/hashtag"
	"go.abhg.dev/goldmark/wikilink"
	"go.yaml.in/yaml/v3"
)

// Section says where in a note a link was found.
type Section int

const (
	// InProperty is a link in a front matter value, such as father: "[[terah]]".
	InProperty Section = iota
	// InVerse is a link in a chapter note's verse.
	InVerse
	// InCrossReferences is a link in a chapter note's cross-reference section.
	InCrossReferences
	// InBody is a link anywhere else in a note's body.
	InBody
)

// Form is how a link is written. The conventions use only Wikilink; the others
// are read so that a check can report them.
type Form int

const (
	// Wikilink is an Obsidian link, such as [[abraham|Abram]].
	Wikilink Form = iota
	// Embed is an Obsidian embed, such as ![[abraham]].
	Embed
	// MarkdownLink is a Markdown link or image, such as [text](url), or a
	// bare URL.
	MarkdownLink
)

// CrossReferencesHeading is the text of the heading that opens the
// cross-reference section of a chapter note.
const CrossReferencesHeading = "Cross-references"

// Note is one note of the vault, as written in its file.
type Note struct {
	// Path is the note's path within the vault, with forward slashes, such as
	// "people/abraham.md".
	Path string
	// Name is the note's name: its file name without ".md", such as "abraham".
	Name string
	// Properties holds the front matter as YAML decodes it.
	Properties map[string]any
	// Body is everything after the front matter, as written, with line endings
	// as "\n".
	Body string
	// Links lists every link in the note, front matter first, then the body
	// in order.
	Links []Link
	// Tags lists the tags in the note's body, such as "prophecy" for
	// #prophecy, in order. Tags in the tags property stay in Properties.
	Tags []string
	// Verses lists a chapter note's verse paragraphs in order. It is empty for
	// every other note.
	Verses []Verse
}

// Link is one link, such as [[genesis-12#^v1|Genesis 12:1]].
type Link struct {
	// Form is how the link is written.
	Form Form
	// Target is the name of the note linked to, such as "genesis-12", or the
	// destination of a Markdown link.
	Target string
	// Block is the block ID linked to, without "^", such as "v1", or "".
	Block string
	// Heading is the heading linked to, such as "Cross-references" in
	// [[genesis-12#Cross-references]], or "".
	Heading string
	// Text is the display text, or "" when the link has none.
	Text string
	// In says where in the note the link was found.
	In Section
	// Property names the front matter property holding the link, when In is
	// InProperty.
	Property string
	// Score is the number written in brackets after a cross-reference, such as
	// "24" or "-2", or "" if there is none.
	Score string
	// Verse is the verse the link belongs to, when In is InVerse or
	// InCrossReferences; 0 otherwise.
	Verse int
}

// Verse is one paragraph of a chapter note's verse text.
type Verse struct {
	// Number is the number the paragraph starts with, or 0 if it starts
	// without one.
	Number int
	// BlockID is the block ID the paragraph ends with, without "^", such as
	// "v1", or "" if it ends without one.
	BlockID string
	// Text is the paragraph between its number and its block ID, written as
	// in the file, links included.
	Text string
}

// IsChapter reports whether the note is a chapter of scripture: a note under
// bible/.
func (n Note) IsChapter() bool {
	return strings.HasPrefix(n.Path, "bible/")
}

// Year returns the year the note starts with: a person's birth, or when an
// event or a period happened or began.
func (n Note) Year() (int, bool) {
	for _, property := range []string{"date_of_birth", "point_in_time", "start_time"} {
		if year, ok := n.Properties[property].(int); ok {
			return year, true
		}
	}

	return 0, false
}

var (
	verseNumber       = regexp.MustCompile(`^(\d+) `)
	trailingBlockID   = regexp.MustCompile(` \^([A-Za-z0-9-]+)$`)
	crossReferenceRow = regexp.MustCompile(`^Verse (\d+):`)
	// linkScore is what follows a cross-reference: its score.
	linkScore = regexp.MustCompile(`^ \((-?\d+)\)`)
)

// errNoFrontMatter is returned for a note that does not start with front
// matter between two "---" lines.
var errNoFrontMatter = errors.New("no front matter")

// markdown parses note bodies the way Obsidian reads them: CommonMark, with
// wikilinks, embeds and tags.
var markdown = goldmark.New(goldmark.WithExtensions(
	&wikilink.Extender{},
	&hashtag.Extender{Variant: hashtag.ObsidianVariant},
)).Parser()

// ParseNote reads one note from its contents. notePath is its path within
// the vault, such as "people/abraham.md".
func ParseNote(notePath string, contents []byte) (Note, error) {
	note := Note{
		Path: notePath,
		Name: strings.TrimSuffix(path.Base(notePath), ".md"),
	}

	frontMatter, body, err := splitFrontMatter(contents)
	if err != nil {
		return Note{}, fmt.Errorf("%s: %w", notePath, err)
	}

	if err := yaml.Unmarshal(frontMatter, &note.Properties); err != nil {
		return Note{}, fmt.Errorf("%s: front matter: %w", notePath, err)
	}

	if note.Properties == nil {
		note.Properties = map[string]any{}
	}

	note.Body = string(body)
	note.Links = propertyLinks(note.Properties)

	r := reader{source: body, isChapter: note.IsChapter()}
	r.read(markdown.Parse(text.NewReader(body)))

	note.Links = append(note.Links, r.links...)
	note.Tags = r.tags
	note.Verses = r.verses

	return note, nil
}

// ReadVault reads every note in fsys, skipping hidden folders such as
// .obsidian, and returns them sorted by path.
func ReadVault(fsys fs.FS) ([]Note, error) {
	var notes []Note

	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if p != "." && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}

			return nil
		}

		if path.Ext(p) != ".md" {
			return nil
		}

		contents, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}

		note, err := ParseNote(p, contents)
		if err != nil {
			return err
		}

		notes = append(notes, note)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading vault: %w", err)
	}

	sort.Slice(notes, func(i, j int) bool { return notes[i].Path < notes[j].Path })

	return notes, nil
}

// splitFrontMatter separates a note's front matter from its body.
// It returns the front matter, then the body.
func splitFrontMatter(contents []byte) ([]byte, []byte, error) {
	contents = bytes.ReplaceAll(contents, []byte("\r\n"), []byte("\n"))

	rest, found := bytes.CutPrefix(contents, []byte("---\n"))
	if !found {
		return nil, nil, errNoFrontMatter
	}

	// Front matter may be empty, so the closing line can follow at once.
	if body, empty := bytes.CutPrefix(rest, []byte("---\n")); empty {
		return nil, body, nil
	}

	if frontMatter, body, closed := bytes.Cut(rest, []byte("\n---\n")); closed {
		return frontMatter, body, nil
	}

	// The closing line may end the file.
	if frontMatter, closed := bytes.CutSuffix(rest, []byte("\n---")); closed {
		return frontMatter, nil, nil
	}

	return nil, nil, errNoFrontMatter
}

// propertyLinks finds the links in front matter values, in property order.
// Obsidian reads a link written in a property value, so each value is read as
// Markdown.
func propertyLinks(properties map[string]any) []Link {
	names := make([]string, 0, len(properties))
	for name := range properties {
		names = append(names, name)
	}

	sort.Strings(names)

	var links []Link

	for _, name := range names {
		for _, s := range stringValues(properties[name]) {
			source := []byte(s)
			r := reader{source: source}

			r.collect(markdown.Parse(text.NewReader(source)), InProperty, 0)

			for _, link := range r.links {
				link.Property = name
				links = append(links, link)
			}
		}
	}

	return links
}

// stringValues returns a property's value if it is a string, or its string
// items if it is a list.
func stringValues(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []any:
		var values []string

		for _, item := range v {
			if s, ok := item.(string); ok {
				values = append(values, s)
			}
		}

		return values
	default:
		return nil
	}
}

// reader walks a parsed note body and collects its verses, links and tags.
type reader struct {
	source    []byte
	isChapter bool
	verses    []Verse
	links     []Link
	tags      []string
}

// read walks the top-level blocks of a body. In a chapter note, paragraphs
// before the first heading are verses, and the list under the
// cross-references heading holds the cross-references.
func (r *reader) read(doc ast.Node) {
	section := InBody
	if r.isChapter {
		section = InVerse
	}

	for block := doc.FirstChild(); block != nil; block = block.NextSibling() {
		if heading, ok := block.(*ast.Heading); ok && r.isChapter {
			section = InBody
			if heading.Level == 2 && r.raw(heading) == CrossReferencesHeading {
				section = InCrossReferences
			}

			r.collect(block, InBody, 0)

			continue
		}

		switch {
		case section == InVerse && block.Kind() == ast.KindParagraph:
			verse := parseVerse(r.raw(block))
			r.verses = append(r.verses, verse)
			r.collect(block, InVerse, verse.Number)
		case section == InCrossReferences && block.Kind() == ast.KindList:
			r.readCrossReferences(block)
		default:
			r.collect(block, InBody, 0)
		}
	}
}

// readCrossReferences reads a cross-reference list, one item per verse, such
// as "- Verse 1: [[acts-7#^v2|Acts 7:2–3]] (14)".
func (r *reader) readCrossReferences(list ast.Node) {
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		verse := 0
		if first := item.FirstChild(); first != nil {
			if m := crossReferenceRow.FindStringSubmatch(r.raw(first)); m != nil {
				verse, _ = strconv.Atoi(m[1])
			}
		}

		r.collect(item, InCrossReferences, verse)
	}
}

// collect adds every link and tag under n.
func (r *reader) collect(n ast.Node, in Section, verse int) {
	_ = ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch node := n.(type) {
		case *wikilink.Node:
			r.links = append(r.links, r.wikilink(node, in, verse))

			return ast.WalkSkipChildren, nil
		case *ast.Link:
			r.links = append(r.links, Link{
				Form: MarkdownLink, Target: string(node.Destination),
				Text: r.inlineText(node), In: in, Verse: verse,
			})

			return ast.WalkSkipChildren, nil
		case *ast.Image:
			r.links = append(r.links, Link{
				Form: MarkdownLink, Target: string(node.Destination),
				Text: r.inlineText(node), In: in, Verse: verse,
			})

			return ast.WalkSkipChildren, nil
		case *ast.AutoLink:
			r.links = append(r.links, Link{
				Form: MarkdownLink, Target: string(node.URL(r.source)),
				In: in, Verse: verse,
			})
		case *hashtag.Node:
			r.tags = append(r.tags, string(node.Tag))
		}

		return ast.WalkContinue, nil
	})
}

// wikilink converts a parsed wikilink or embed.
func (r *reader) wikilink(node *wikilink.Node, in Section, verse int) Link {
	link := Link{Form: Wikilink, Target: string(node.Target), In: in, Verse: verse}
	if node.Embed {
		link.Form = Embed
	}

	whole := string(node.Target)

	if len(node.Fragment) > 0 {
		whole += "#" + string(node.Fragment)

		if block, ok := strings.CutPrefix(string(node.Fragment), "^"); ok {
			link.Block = block
		} else {
			link.Heading = string(node.Fragment)
		}
	}

	// Without a "|", the parser uses the whole link as its text.
	if label := r.inlineText(node); label != whole {
		link.Text = label
	}

	if after, ok := node.NextSibling().(*ast.Text); ok && in == InCrossReferences {
		if m := linkScore.FindSubmatch(after.Segment.Value(r.source)); m != nil {
			link.Score = string(m[1])
		}
	}

	return link
}

// inlineText returns the text of an inline node's children, as written.
func (r *reader) inlineText(n ast.Node) string {
	var b strings.Builder

	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		if t, ok := child.(*ast.Text); ok {
			b.Write(t.Segment.Value(r.source))
		} else {
			b.WriteString(r.inlineText(child))
		}
	}

	return b.String()
}

// raw returns a block's text exactly as written in the file, its lines joined
// by newlines.
func (r *reader) raw(n ast.Node) string {
	lines := n.Lines()
	parts := make([]string, 0, lines.Len())

	for i := range lines.Len() {
		line := lines.At(i)
		parts = append(parts, strings.TrimRight(string(line.Value(r.source)), "\n"))
	}

	return strings.Join(parts, "\n")
}

// parseVerse reads one verse paragraph, such as "1 Then … ^v1".
func parseVerse(paragraph string) Verse {
	var verse Verse

	s := paragraph

	if m := verseNumber.FindStringSubmatch(s); m != nil {
		verse.Number, _ = strconv.Atoi(m[1])
		s = s[len(m[0]):]
	}

	if m := trailingBlockID.FindStringSubmatch(s); m != nil {
		verse.BlockID = m[1]
		s = s[:len(s)-len(m[0])]
	}

	verse.Text = s

	return verse
}
