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
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/tidwall/gjson"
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

	name := strings.TrimSuffix(path.Base(file), path.Ext(file))

	for batch := range slices.Chunk(entriesIn(name, &document), batchSize) {
		items, err := lookUp(ctx, api, batch)
		if err != nil {
			return err
		}

		for _, entry := range batch {
			item := items.Get(entry.id)
			if !item.Exists() || item.Get("missing").Exists() {
				return fmt.Errorf("%s: %s is not on Wikidata", entry.name, entry.id)
			}

			if to := item.Get("redirects.to"); to.Exists() {
				return fmt.Errorf("%s: %s redirects to %s", entry.name, entry.id, to)
			}

			_, _ = fmt.Fprintf(stdout, "%s: %s, %s, %s\n", entry.name, entry.id,
				inEnglish(item.Get("labels"), "no label"), inEnglish(item.Get("descriptions"), "no description"))
		}
	}

	return nil
}

// entriesIn names each ID after the key it sits under, or the file if it is at the top. It
// leaves out a wikidata that is ~.
func entriesIn(name string, node *yaml.Node) []entry {
	var entries []entry

	for i, child := range node.Content {
		key := name
		if node.Kind == yaml.MappingNode && i%2 == 1 { // keys and values take turns
			key = node.Content[i-1].Value
		}

		if key == "wikidata" && child.ShortTag() == "!!str" {
			entries = append(entries, entry{name, child.Value})
		}

		entries = append(entries, entriesIn(key, child)...)
	}

	return entries
}

// lookUp returns the items by ID.
func lookUp(ctx context.Context, api string, entries []entry) (gjson.Result, error) {
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.id)
	}

	query := url.Values{
		"action": {"wbgetentities"},
		"format": {"json"},
		"ids":    {strings.Join(ids, "|")},
		"props":  {"info|labels|descriptions"}, // info has the redirects
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"?"+query.Encode(), nil)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("request: %w", err)
	}

	req.Header.Set("User-Agent", userAgent)

	client := &http.Client{Timeout: time.Minute}

	resp, err := client.Do(req)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("look up: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("look up: %w", err)
	}

	if resp.StatusCode != http.StatusOK || !gjson.ValidBytes(answer) {
		return gjson.Result{}, fmt.Errorf("look up: %s from %s: %.100q", resp.Status, api, answer)
	}

	// An ID higher than any item's is an error, unlike one that was deleted.
	if info := gjson.GetBytes(answer, "error.info"); info.Exists() {
		return gjson.Result{}, fmt.Errorf("look up: %s", info)
	}

	return gjson.GetBytes(answer, "entities"), nil
}

// inEnglish returns the English text, or else the one for all languages, "mul", or else the
// first there is.
func inEnglish(texts gjson.Result, none string) string {
	return cmp.Or(texts.Get("en.value").String(), texts.Get("mul.value").String(), texts.Get("@values.0.value").String(), none)
}
