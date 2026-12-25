// Package library downloads the files the vault is imported from.
package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// File is one file of a source, downloaded as published.
type File struct {
	// Source is the source's name, as CREDITS.md writes it.
	Source string `json:"source"`
	// Name is the file's name in the download folder.
	Name string `json:"name"`
	// URL is where the file is published.
	URL string `json:"url"`
}

const (
	bsb         = "Berean Standard Bible"
	theographic = "Theographic Bible Metadata"
	tipnr       = "TIPNR"
	crossRefs   = "OpenBible.info Cross References"
	geocoding   = "OpenBible.info Bible Geocoding"

	theographicURL = "https://raw.githubusercontent.com/robertrouse/theographic-bible-metadata/master/json/"
	geocodingURL   = "https://raw.githubusercontent.com/openbibleinfo/Bible-Geocoding-Data/main/data/"
)

// Files lists every file the import reads. Wikipedia and Wikidata are not
// downloaded in bulk: they are looked up one entity at a time.
var Files = []File{
	{bsb, "bsb.txt", "https://bereanbible.com/bsb.txt"},
	{tipnr, "tipnr.txt", "https://raw.githubusercontent.com/STEPBible/STEPBible-Data/master/Proper%20Nouns/" +
		"TIPNR%20-%20Translators%20Individualised%20Proper%20Names%20with%20all%20References%20-%20STEPBible.org%20CC%20BY.txt"},
	{theographic, "theographic-people.json", theographicURL + "people.json"},
	{theographic, "theographic-people-groups.json", theographicURL + "peopleGroups.json"},
	{theographic, "theographic-places.json", theographicURL + "places.json"},
	{theographic, "theographic-events.json", theographicURL + "events.json"},
	{theographic, "theographic-verses.json", theographicURL + "verses.json"},
	{crossRefs, "cross-references.zip", "https://a.openbible.info/data/cross-references.zip"},
	{geocoding, "geocoding-ancient.jsonl", geocodingURL + "ancient.jsonl"},
	{geocoding, "geocoding-modern.jsonl", geocodingURL + "modern.jsonl"},
}

// Record says when a file was downloaded and what it contained.
type Record struct {
	File

	// Downloaded is the day the file was downloaded, such as "2026-12-11".
	Downloaded string `json:"downloaded"`
	// SHA256 is the checksum of the file's contents, in hex.
	SHA256 string `json:"sha256"`
}

// ManifestName is the name of the file, in the download folder, that records
// each download.
const ManifestName = "manifest.json"

// fileMode lets anyone read the files, like any download: they are
// published data, and os.CreateTemp would otherwise leave them private.
const fileMode = 0o644

var errStatus = errors.New("unexpected HTTP status")

// Fetch downloads f into dir, replacing any earlier copy only once the
// download is complete, and returns its record. now is the time of the
// download.
func Fetch(ctx context.Context, client *http.Client, f File, dir string, now time.Time) (Record, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}
	defer func() { _ = resp.Body.Close() }() // only read from, so nothing to report

	if resp.StatusCode != http.StatusOK {
		return Record{}, fmt.Errorf("%s: %w %s from %s", f.Name, errStatus, resp.Status, f.URL)
	}

	if err = os.MkdirAll(dir, 0o750); err != nil {
		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}

	tmp, err := os.CreateTemp(dir, f.Name+".*.part")
	if err != nil {
		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // gone already after a successful rename

	hash := sha256.New()

	if _, err = io.Copy(io.MultiWriter(tmp, hash), resp.Body); err != nil {
		_ = tmp.Close()

		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}

	if err = tmp.Chmod(fileMode); err != nil {
		_ = tmp.Close()

		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}

	if err = tmp.Close(); err != nil {
		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}

	if err = os.Rename(tmp.Name(), filepath.Join(dir, f.Name)); err != nil {
		return Record{}, fmt.Errorf("%s: %w", f.Name, err)
	}

	return Record{
		File:       f,
		Downloaded: now.UTC().Format(time.DateOnly),
		SHA256:     hex.EncodeToString(hash.Sum(nil)),
	}, nil
}

// WriteManifest records every download in dir/manifest.json.
func WriteManifest(dir string, records []Record) error {
	data, _ := json.MarshalIndent(records, "", "  ") // records hold only strings

	path := filepath.Join(dir, ManifestName)

	if err := os.WriteFile(path, append(data, '\n'), fileMode); err != nil {
		return fmt.Errorf("manifest: %w", err)
	}

	// WriteFile keeps the mode of a file that already exists.
	if err := os.Chmod(path, fileMode); err != nil {
		return fmt.Errorf("manifest: %w", err)
	}

	return nil
}
