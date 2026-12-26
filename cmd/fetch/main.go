// Command fetch downloads the source files into tmp/sources. It stops at the
// first download that fails, and keeps the old copy of that file.
//
// Usage:
//
//	fetch
//
// It exits 1 if it cannot download or write a file, or is given arguments.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	stepBible   = "https://raw.githubusercontent.com/STEPBible/STEPBible-Data/master/"
	theographic = "https://raw.githubusercontent.com/robertrouse/theographic-bible-metadata/master/json/"
	geocoding   = "https://raw.githubusercontent.com/openbibleinfo/Bible-Geocoding-Data/main/data/"
)

// file is a source file: its name in tmp/sources and where it is published.
type file struct {
	name, url string
}

var files = []file{
	{"bsb.txt", "https://bereanbible.com/bsb.txt"},
	{"tipnr.txt", stepBible + "Proper%20Nouns/TIPNR%20-%20Translators%20Individualised%20Proper%20Names" +
		"%20with%20all%20References%20-%20STEPBible.org%20CC%20BY.txt"},
	{"theographic-people.json", theographic + "people.json"},
	{"theographic-people-groups.json", theographic + "peopleGroups.json"},
	{"theographic-places.json", theographic + "places.json"},
	{"theographic-events.json", theographic + "events.json"},
	{"theographic-verses.json", theographic + "verses.json"},
	{"cross-references.zip", "https://a.openbible.info/data/cross-references.zip"},
	{"geocoding-ancient.jsonl", geocoding + "ancient.jsonl"},
	{"geocoding-modern.jsonl", geocoding + "modern.jsonl"},
}

var errUsage = errors.New("usage: fetch")

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout, "tmp/sources", files); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run downloads the files into dir, in order, up to the first that fails.
func run(ctx context.Context, args []string, stdout io.Writer, dir string, files []file) error {
	if len(args) > 0 {
		return errUsage
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	defer func() { _ = root.Close() }()

	client := &http.Client{Timeout: 10 * time.Minute}

	for _, f := range files {
		if err = download(ctx, client, root, f); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}

		_, _ = fmt.Fprintf(stdout, "%s/%s\n", dir, f.name)
	}

	return nil
}

// download replaces the old copy of f only once the new one is complete.
func download(ctx context.Context, client *http.Client, root *os.Root, f file) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.url, nil)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s from %s", resp.Status, f.url)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}

	part := f.name + ".part"

	if err = root.WriteFile(part, data, 0o644); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	if err = root.Rename(part, f.name); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	return nil
}
