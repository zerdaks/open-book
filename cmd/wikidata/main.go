// Command wikidata looks up every wikidata in one file, and prints its name, ID, label and
// description, to show that the ID is for the right thing. It stops at the first ID that
// Wikidata does not have or redirects to another.
//
// Usage:
//
//	wikidata <file>
//
// The file is a note or a YAML file, such as docs/decisions/genesis-12.yaml. It exits 1 if it
// finds a problem, cannot read the file or reach Wikidata, or is not given one file.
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
	"path"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	wikidataAPI = "https://www.wikidata.org/w/api.php"
	userAgent   = "open-book (https://github.com/zerdaks/open-book)" // Wikimedia asks for a name and a contact
	batchSize   = 50                                                 // the most that wbgetentities takes
)

var errUsage = errors.New("usage: wikidata <file>")

type entry struct {
	name string
	id   string
}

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
	err := run(context.Background(), os.Args[1:], os.Stdout, os.DirFS("."), wikidataAPI)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer, folder fs.FS, api string) error {
	if len(args) != 1 {
		return errUsage
	}

	file := args[0]

	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	// This reads only the first YAML document, which is a note's front matter.
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}

	entries := entriesIn(strings.TrimSuffix(path.Base(file), path.Ext(file)), &document)
	slices.SortStableFunc(entries, byName)

	client := &http.Client{Timeout: time.Minute}

	for batch := range slices.Chunk(entries, batchSize) {
		ids := make([]string, 0, len(batch))
		for _, entry := range batch {
			ids = append(ids, entry.id)
		}

		items, err := lookUp(ctx, client, api, ids)
		if err != nil {
			return err
		}

		for _, entry := range batch {
			found, ok := items[entry.id]
			if !ok || found.Missing != nil {
				return fmt.Errorf("%s: %s is not on Wikidata", entry.name, entry.id)
			}

			if found.Redirects != nil {
				return fmt.Errorf("%s: %s redirects to %s", entry.name, entry.id, found.Redirects.To)
			}

			_, _ = fmt.Fprintf(stdout, "%s: %s, %s, %s\n", entry.name, entry.id,
				inEnglish(found.Labels, "no label"), inEnglish(found.Descriptions, "no description"))
		}
	}

	return nil
}

// entriesIn names each ID after the key it sits under, or the file if it is at the top. It
// leaves out a wikidata that is ~.
func entriesIn(name string, node *yaml.Node) []entry {
	var entries []entry

	if node.Kind != yaml.MappingNode {
		for _, child := range node.Content {
			entries = append(entries, entriesIn(name, child)...)
		}

		return entries
	}

	for pair := range slices.Chunk(node.Content, 2) {
		key, value := pair[0].Value, pair[1]
		if key == "wikidata" && value.ShortTag() == "!!str" {
			entries = append(entries, entry{name, value.Value})
		} else {
			entries = append(entries, entriesIn(key, value)...)
		}
	}

	return entries
}

func byName(a, b entry) int { return strings.Compare(a.name, b.name) }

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
