package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeWikidata gives the same answer to every request, and keeps the requests.
type fakeWikidata struct {
	status   int
	answer   string
	requests []*http.Request
}

func (f *fakeWikidata) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.requests = append(f.requests, r)

	w.WriteHeader(f.status)
	_, _ = w.Write([]byte(f.answer))
}

// serve returns the address of a local server, so that no test uses the network.
func serve(t *testing.T, fake *fakeWikidata) string {
	t.Helper()

	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)

	return server.URL
}

func newFolder(data string) fstest.MapFS {
	return fstest.MapFS{"docs/names.yaml": {Data: []byte(data)}}
}

func TestRun(t *testing.T) {
	fake := &fakeWikidata{status: http.StatusOK, answer: `{"entities": {
		"Q1": {"labels": {"de": {"value": "Abraham (de)"}, "en": {"value": "Abraham"}},
			"descriptions": {"de": {"value": "Stammvater"}, "en": {"value": "patriarch"}}},
		"Q2": {"labels": {"de": {"value": "Lot (de)"}, "mul": {"value": "Lot"}},
			"descriptions": {"fr": {"value": "neveu"}, "de": {"value": "Neffe"}}},
		"Q3": {"labels": {}, "descriptions": {}},
		"Q4": {"labels": {"en": {"value": "Chaldea"}}, "descriptions": {"en": {"value": "country"}}},
		"Q5": {"labels": {"en": {"value": "Tower of Babel"}}, "descriptions": {"en": {"value": "myth"}}},
		"Q6": {"labels": {"en": {"value": "Lifetime"}}, "descriptions": {"en": {"value": "period"}}}
	}}`}

	var stdout bytes.Buffer

	require.NoError(t, run(t.Context(), []string{"docs/names.yaml"}, &stdout, newFolder(`
people: {Lot: {wikidata: Q2}, Abraham: {wikidata: Q1}, Iscah: {theographic_id: recTm23wkG8napV5L, wikidata: ~}}
places: {Ur (city): {wikidata: Q3}}
groups: {Chaldeans: {wikidata: Q4}}
events: {Tower of Babel: {theographic_id: recTm23wkG8napV5L, wikidata: Q5}}
periods: {Lifetime of Abraham: {theographic_id: recTm23wkG8napV5L, wikidata: Q6}}
links: {1: [Abram: Abraham]}
`), serve(t, fake)))

	assert.Equal(t, `Abraham: Q1, Abraham, patriarch
Chaldeans: Q4, Chaldea, country
Lifetime of Abraham: Q6, Lifetime, period
Lot: Q2, Lot, Neffe
Tower of Babel: Q5, Tower of Babel, myth
Ur (city): Q3, no label, no description
`, stdout.String())

	require.Len(t, fake.requests, 1)
	assert.Equal(t, "open-book (https://github.com/zerdaks/open-book)", fake.requests[0].UserAgent())
	assert.Equal(t, "wbgetentities", fake.requests[0].FormValue("action"))
	assert.Equal(t, "Q1|Q4|Q6|Q2|Q5|Q3", fake.requests[0].FormValue("ids"))
}

func TestRun_Note(t *testing.T) {
	fake := &fakeWikidata{status: http.StatusOK, answer: `{"entities": {
		"Q1": {"labels": {"en": {"value": "The City of God"}}, "descriptions": {"en": {"value": "book"}}}
	}}`}
	folder := fstest.MapFS{"vault/city-of-god.md": {Data: []byte("---\naliases: [City of God]\nwikidata: Q1\n---\n\n1 Text: that is [[not]] YAML: ^v1\n")}}

	var stdout bytes.Buffer

	require.NoError(t, run(t.Context(), []string{"vault/city-of-god.md"}, &stdout, folder, serve(t, fake)))
	assert.Equal(t, "city-of-god: Q1, The City of God, book\n", stdout.String())
}

func TestRun_Batches(t *testing.T) {
	var people, items []string

	for i := 1; i <= 51; i++ {
		people = append(people, fmt.Sprintf("Person %02d: {wikidata: Q%d}", i, i))
		items = append(items, fmt.Sprintf(`"Q%d": {}`, i))
	}

	fake := &fakeWikidata{status: http.StatusOK, answer: `{"entities": {` + strings.Join(items, ",") + `}}`}

	var stdout bytes.Buffer

	require.NoError(t, run(t.Context(), []string{"docs/names.yaml"}, &stdout, newFolder("people: {"+strings.Join(people, ", ")+"}"), serve(t, fake)))

	assert.Equal(t, 51, strings.Count(stdout.String(), "\n"))
	require.Len(t, fake.requests, 2)
	assert.Len(t, strings.Split(fake.requests[0].FormValue("ids"), "|"), 50)
	assert.Equal(t, "Q51", fake.requests[1].FormValue("ids"))
}

func TestRun_Usage(t *testing.T) {
	for _, args := range [][]string{nil, {"docs/names.yaml", "docs/others.yaml"}} {
		require.ErrorIs(t, run(t.Context(), args, nil, nil, ""), errUsage)
	}
}

func TestRun_Problems(t *testing.T) {
	tests := map[string]struct {
		status       int
		answer, want string
	}{
		"a missing ID": {
			http.StatusOK, `{"entities": {"Q1": {"id": "Q1", "missing": ""}}}`, "Lot: Q1 is not on Wikidata",
		},
		"an ID higher than any item's": {
			http.StatusOK, `{"error": {"code": "no-such-entity", "info": "Could not find Q1.", "id": "Q1"}}`, "look up: Could not find Q1.",
		},
		"an ID left out of the answer": {
			http.StatusOK, `{"entities": {}}`, "Lot: Q1 is not on Wikidata",
		},
		"a redirect": {
			http.StatusOK, `{"entities": {"Q1": {"id": "Q2", "redirects": {"from": "Q1", "to": "Q2"}}}}`, "Lot: Q1 redirects to Q2",
		},
		"another error": {
			http.StatusOK, `{"error": {"code": "maxlag", "info": "Waiting for a server."}}`, "look up: Waiting for a server.",
		},
		"a refused request": {
			http.StatusTooManyRequests, "", "look up: 429 Too Many Requests from ",
		},
		"an answer that is not JSON": {
			http.StatusOK, "<html>", "look up: invalid character",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var stdout bytes.Buffer

			url := serve(t, &fakeWikidata{status: test.status, answer: test.answer})

			require.ErrorContains(t, run(t.Context(), []string{"docs/names.yaml"}, &stdout, newFolder("people: {Lot: {wikidata: Q1}}"), url), test.want)
			assert.Empty(t, stdout.String())
		})
	}
}

func TestRun_BadFile(t *testing.T) {
	err := run(t.Context(), []string{"docs/others.yaml"}, nil, newFolder(""), "")
	require.ErrorContains(t, err, "reading file: open docs/others.yaml")

	err = run(t.Context(), []string{"docs/names.yaml"}, nil, newFolder("people: {"), "")
	require.ErrorContains(t, err, "docs/names.yaml: yaml: ")
}
