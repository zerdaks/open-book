package borders

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/legacybrief"
	"github.com/zerdaks/open-book/internal/library"
	"github.com/zerdaks/open-book/internal/vault"
	"github.com/zerdaks/open-book/internal/write"
)

// folder is the vault folder that holds border notes.
const folder = "borders"

// Result is what writing a chapter's borders changes in the vault.
type Result struct {
	// Files lists every border note of the chapter, changed or not.
	Files []write.File
	// Removed lists the paths of the chapter's border notes no longer in its
	// borders file, to delete.
	Removed []string
}

// Notes writes the notes of a chapter's borders, as Read returns them. notes
// is the vault as it is: a border note already there keeps its style and its
// body, and a new one gets the lowest style its region's other border notes
// do not use. It touches no note but the chapter's border notes. It returns
// problems, and no notes, if two descriptions would share a note.
func Notes(chapter string, borders []Border, notes []vault.Note) (Result, []string, error) {
	book, number, err := legacybrief.ParseChapter(chapter)
	if err != nil {
		return Result{}, nil, fmt.Errorf("%w: %w", errChapter, err)
	}

	var result Result

	listed := map[string]bool{}
	for _, b := range borders {
		listed[noteName(b, chapter)] = true
	}

	existing := map[string]vault.Note{}
	// used holds the styles of each region's border notes that stay.
	used := map[string][]int{}

	for _, n := range notes {
		if !strings.HasPrefix(n.Path, folder+"/") {
			continue
		}

		if isOf(n, chapter) && !listed[n.Name] {
			result.Removed = append(result.Removed, n.Path)

			continue
		}

		existing[n.Name] = n

		if region, style, ok := regionStyle(n); ok {
			used[region] = append(used[region], style)
		}
	}

	var problems []string

	written := map[string]bool{}

	for _, b := range borders {
		name := noteName(b, chapter)
		if written[name] {
			problems = append(problems, fmt.Sprintf("%s: two descriptions start at verse %d: give one note each", b.RegionName, slices.Min(b.Verses)))

			continue
		}

		written[name] = true

		n, kept := existing[name]

		_, style, ok := regionStyle(n)
		if !kept || !ok {
			style = lowestFree(used[b.Region])
			used[b.Region] = append(used[b.Region], style)
		}

		contents, err := borderNote(b, book, number, style, n.Body)
		if err != nil {
			return Result{}, nil, err
		}

		result.Files = append(result.Files, write.File{Path: folder + "/" + name + ".md", Contents: contents})
	}

	if len(problems) > 0 {
		return Result{}, problems, nil
	}

	return result, nil, nil
}

// noteName names a border's note after its region, chapter and first verse,
// such as "canaan-genesis-10-19".
func noteName(b Border, chapter string) string {
	return b.Region + "-" + chapter + "-" + strconv.Itoa(slices.Min(b.Verses))
}

// isOf reports whether a border note cites a verse of the chapter.
func isOf(n vault.Note, chapter string) bool {
	return slices.ContainsFunc(n.Links, func(l vault.Link) bool {
		return l.In == vault.InProperty && l.Property == "verses" && l.Target == chapter
	})
}

// regionStyle returns a border note's region and style.
func regionStyle(n vault.Note) (string, int, bool) {
	style, ok := n.Properties["style"].(int)

	for _, l := range n.Links {
		if l.In == vault.InProperty && l.Property == "border_of" {
			return l.Target, style, ok
		}
	}

	return "", 0, false
}

// lowestFree returns the lowest style above 0 not in used.
func lowestFree(used []int) int {
	style := 1
	for slices.Contains(used, style) {
		style++
	}

	return style
}

// borderNote writes one border's note.
func borderNote(b Border, book library.Book, chapter, style int, body string) (string, error) {
	refs := make([]library.Ref, 0, len(b.Verses))
	for _, v := range b.Verses {
		refs = append(refs, library.Ref{Book: book.OSIS, Chapter: chapter, Verse: v})
	}

	verses := write.Passages(refs)

	displays := make([]string, 0, len(verses))
	for _, link := range verses {
		_, display, _ := strings.Cut(strings.TrimSuffix(link, "]]"), "|")
		displays = append(displays, display)
	}

	places := make([]string, 0, len(b.Places))
	for _, p := range b.Places {
		places = append(places, "[["+p+"]]")
	}

	var f write.FrontMatter

	// "Canaan (land)" reads "Canaan (Genesis 10:19)", not "Canaan (land) (Genesis 10:19)".
	name, _, _ := strings.Cut(b.RegionName, " (")
	f.Texts("aliases", name+" ("+strings.Join(displays, ", ")+")")
	f.Text("instance_of", "border")
	f.Links("verses", verses...)
	f.Link("border_of", "[["+b.Region+"]]")
	f.Links("border_places", places...)
	f.Number("style", style)
	f.Texts("sources", write.BSB)

	contents, err := f.Note(body)
	if err != nil {
		return "", fmt.Errorf("%s: %w", b.RegionName, err)
	}

	return contents, nil
}
