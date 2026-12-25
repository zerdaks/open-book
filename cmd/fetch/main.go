// Command fetch downloads every source file into folder, which defaults to
// "tmp/sources", and records each file's download day and SHA-256 checksum in
// its manifest.json.
//
// Usage:
//
//	fetch [folder]
//
// It stops at the first failure, leaving the manifest of the last complete
// fetch, and exits 2.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/zerdaks/open-book/internal/library"
)

// Exit codes, shared with the other commands.
const (
	exitOK    = 0
	exitError = 2
)

const usage = "usage: fetch [folder]"

// web is what fetch downloads with.
type web struct {
	client *http.Client
	now    func() time.Time
	files  []library.File
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, web{
		client: &http.Client{Timeout: 10 * time.Minute},
		now:    time.Now,
		files:  library.Files,
	}))
}

// run downloads the files and writes the manifest.
func run(ctx context.Context, args []string, stdout, stderr io.Writer, w web) int {
	if len(args) > 1 {
		printf(stderr, "%s\n", usage)

		return exitError
	}

	dir := "tmp/sources"
	if len(args) == 1 {
		dir = args[0]
	}

	records := make([]library.Record, 0, len(w.files))

	for _, f := range w.files {
		record, err := library.Fetch(ctx, w.client, f, dir, w.now())
		if err != nil {
			printf(stderr, "fetch: %v\n%s/%s was not updated; run fetch again\n", err, dir, library.ManifestName)

			return exitError
		}

		printf(stdout, "%s/%s  sha256 %s\n", dir, f.Name, record.SHA256)

		records = append(records, record)
	}

	if err := library.WriteManifest(dir, records); err != nil {
		printf(stderr, "fetch: %v\n", err)

		return exitError
	}

	printf(stdout, "%s: %s, recorded in %s\n", dir, count(len(records), "file"), library.ManifestName)

	return exitOK
}

// count returns n and the noun, plural unless n is 1, such as "12 files".
func count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}

	return fmt.Sprintf("%d %s", n, noun)
}

// printf writes to w, ignoring errors: a failed terminal write has nowhere to go.
func printf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}
