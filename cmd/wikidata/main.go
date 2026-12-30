// Command wikidata looks up every wikidata in one chapter's decisions, and prints each entry's
// name, ID, label and description, to show that the ID is for the right thing. It uses English,
// or another language if there is none. It stops at the first ID that Wikidata does not have or
// redirects to another.
//
// Usage:
//
//	wikidata <chapter>
//
// The chapter is the name of its note, such as genesis-12. It exits 1 if it finds a problem,
// cannot read the file or reach Wikidata, or is not given one chapter.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
)

const (
	wikidataAPI = "https://www.wikidata.org/w/api.php"
	userAgent   = "open-book (https://github.com/zerdaks/open-book)" // Wikimedia asks for a name and a contact
	batchSize   = 50                                                 // the most that wbgetentities takes
)

var errUsage = errors.New("usage: wikidata <chapter>")

// response is what wbgetentities returns: either the items, by the ID asked for, or an error.
type response struct {
	Entities map[string]item `json:"entities"`
	Error    *struct {
		Info string `json:"info"`
	} `json:"error"`
}

type item struct {
	Missing   *string `json:"missing"` // "" if there is no such item
	Redirects *struct {
		To string `json:"to"`
	} `json:"redirects"`
	Labels       map[string]text `json:"labels"` // by language, such as "en"
	Descriptions map[string]text `json:"descriptions"`
}

type text struct {
	Value string `json:"value"`
}

func main() {
	err := run(context.Background(), os.Args[1:], os.Stdout, os.DirFS("docs/decisions"), wikidataAPI)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer, decisionsFolder fs.FS, api string) error {
	if len(args) != 1 {
		return errUsage
	}

	chapter, err := bible.ParseChapter(args[0])
	if err != nil {
		return err
	}

	schema, err := decision.LoadSchema()
	if err != nil {
		return err
	}

	file := chapter.String() + ".yaml"

	data, err := fs.ReadFile(decisionsFolder, file)
	if err != nil {
		return fmt.Errorf("reading decisions: %w", err)
	}

	loaded, err := decision.Load(schema, data)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}

	ids := idsIn(loaded)
	client := &http.Client{Timeout: time.Minute}

	for names := range slices.Chunk(slices.Sorted(maps.Keys(ids)), batchSize) {
		batch := make([]string, 0, len(names))
		for _, name := range names {
			batch = append(batch, ids[name])
		}

		items, err := lookUp(ctx, client, api, batch)
		if err != nil {
			return err
		}

		for _, name := range names {
			found, ok := items[ids[name]]
			if !ok || found.Missing != nil {
				return fmt.Errorf("%s: %s is not on Wikidata", name, ids[name])
			}

			if found.Redirects != nil {
				return fmt.Errorf("%s: %s redirects to %s", name, ids[name], found.Redirects.To)
			}

			_, _ = fmt.Fprintf(stdout, "%s: %s, %s, %s\n", name, ids[name],
				inEnglish(found.Labels, "no label"), inEnglish(found.Descriptions, "no description"))
		}
	}

	return nil
}

// idsIn returns the Wikidata IDs by the names of their entries.
func idsIn(loaded *decision.Decision) map[string]string {
	ids := map[string]string{}

	for name, person := range loaded.People {
		ids[name] = person.Wikidata
	}

	for name, place := range loaded.Places {
		ids[name] = place.Wikidata
	}

	for name, group := range loaded.Groups {
		ids[name] = group.Wikidata
	}

	for name, event := range loaded.Events {
		ids[name] = event.Wikidata
	}

	for name, period := range loaded.Periods {
		ids[name] = period.Wikidata
	}

	for name, id := range ids {
		if id == "" {
			delete(ids, name)
		}
	}

	return ids
}

// lookUp returns the items by ID.
func lookUp(ctx context.Context, client *http.Client, api string, ids []string) (map[string]item, error) {
	query := url.Values{
		"action": {"wbgetentities"},
		"format": {"json"},
		"ids":    {strings.Join(ids, "|")},
		"props":  {"info|labels|descriptions"}, // info has the redirects
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("look up: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("look up: %s from %s", resp.Status, api)
	}

	var found response
	if err = json.NewDecoder(resp.Body).Decode(&found); err != nil {
		return nil, fmt.Errorf("look up: %w", err)
	}

	// An ID higher than any item's is an error, unlike one that was deleted.
	if found.Error != nil {
		return nil, fmt.Errorf("look up: %s", found.Error.Info)
	}

	return found.Entities, nil
}

// inEnglish returns the English text. If there is none, it returns the one for all languages,
// "mul", or else the first by language code. If there is no text at all, it returns none.
func inEnglish(texts map[string]text, none string) string {
	for _, language := range append([]string{"en", "mul"}, slices.Sorted(maps.Keys(texts))...) {
		if found, ok := texts[language]; ok {
			return found.Value
		}
	}

	return none
}
