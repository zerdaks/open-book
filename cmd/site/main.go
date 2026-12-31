// Command site loads the notes in vault and docs/relations.json, then writes the data of the
// site's pages into site/src/data and of its maps into site/public/places.json. If the notes
// or the relations have a problem, it keeps the old files.
//
// Usage:
//
//	site
//
// It exits 1 if it finds a problem, cannot read or write a file, or is given arguments.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/zerdaks/open-book/internal/mapdata"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/pages"
	"github.com/zerdaks/open-book/internal/relations"
)

var errUsage = errors.New("usage: site")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.DirFS("vault"), os.DirFS("docs"), "site"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, vault, docsFolder fs.FS, dir string) error {
	if len(args) > 0 {
		return errUsage
	}

	all, err := notes.Load(vault)
	if err != nil {
		return fmt.Errorf("vault: %w", err)
	}

	file, err := fs.ReadFile(docsFolder, "relations.json")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("reading relations: %w", err)
	}

	if len(file) > 0 {
		all.Relations, err = relations.Load(file)
		if err != nil {
			return fmt.Errorf("docs/relations.json: %w", err)
		}
	}

	if len(all.Relations.Notes) == 0 {
		_, _ = fmt.Fprintln(stdout, "warning: docs/relations.json is missing or empty, so pages leave out what it lists")
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	defer func() { _ = root.Close() }()

	// A deleted note must leave no page.
	if err = root.RemoveAll("src/data"); err != nil {
		return fmt.Errorf("remove old pages: %w", err)
	}

	data := dataOf(all)
	for page, shows := range data {
		if err = save(root, "src/data/"+page+".json", shows); err != nil {
			return fmt.Errorf("%s: %w", page, err)
		}
	}

	places := mapdata.Places(all)
	if err = save(root, "public/places.json", places); err != nil {
		return fmt.Errorf("places.json: %w", err)
	}

	_, _ = fmt.Fprintf(stdout, "%s/src/data: pages: %d\n", dir, len(data))
	_, _ = fmt.Fprintf(stdout, "%s/public/places.json: places: %d\n", dir, len(places))

	return nil
}

// dataOf returns what each page shows, by its address, such as "people/abraham".
func dataOf(all *notes.Notes) map[string]any {
	data := map[string]any{
		"home":    pages.NewHome(all),
		"people":  pages.NewPeople(all.People),
		"places":  pages.NewPlaces(all.Places),
		"groups":  pages.NewGroups(all.Groups),
		"events":  pages.NewEvents(all),
		"periods": pages.NewPeriods(all),
	}

	for file := range all.Chapters {
		dash := strings.LastIndex(file, "-") // "1-samuel-3" is "bible/1-samuel/3"
		data["bible/"+file[:dash]+"/"+file[dash+1:]] = pages.NewChapter(all, file)
	}

	for file := range all.People {
		data["people/"+file] = pages.NewPerson(all, file)
	}

	for file := range all.Places {
		data["places/"+file] = pages.NewPlace(all, file)
	}

	for file := range all.Groups {
		data["groups/"+file] = pages.NewGroup(all, file)
	}

	for file := range all.Events {
		data["events/"+file] = pages.NewEvent(all, file)
	}

	for file := range all.Periods {
		data["periods/"+file] = pages.NewPeriod(all, file)
	}

	for file := range all.Claims {
		data["claims/"+file] = pages.NewClaim(all, file)
	}

	return data
}

func save(root *os.Root, file string, contents any) error {
	data, err := json.Marshal(contents)
	if err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}

	if err = root.MkdirAll(path.Dir(file), 0o750); err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	if err = root.WriteFile(file, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	return nil
}
