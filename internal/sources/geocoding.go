package sources

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

// AncientPlace is one place named in the Bible, from OpenBible.info's
// ancient.jsonl, with the modern sites proposed for it.
type AncientPlace struct {
	// ID is OpenBible.info's id, such as "aea17b7".
	ID string
	// Name is its name, such as "Abana".
	Name string
	// Types lists its kinds, such as "settlement" or "river".
	Types []string
	// Verses lists the verses that name it, in OSIS form.
	Verses []string
	// Identifications lists the proposed sites, most likely first.
	Identifications []Identification
	// TIPNR and Wikidata list the TIPNR names, such as "Haran@Gen.11.31", and
	// the Wikidata items, such as "Q199547", that OpenBible.info links the
	// place to. OpenBible.info's TIPNR names lack TIPNR's own ending, the
	// hyphen and last book.
	TIPNR, Wikidata []string
}

// The keys under which OpenBible.info's linked_data holds each source.
const (
	linkedTIPNR    = "s3b25cf"
	linkedWikidata = "s7cc8b2"
)

// linkedIDs is one source's entry in linked_data: one ID, or several.
type linkedIDs struct {
	ID  string   `json:"id"`
	IDs []string `json:"ids"`
}

func (l linkedIDs) list() []string {
	if l.ID != "" {
		return append([]string{l.ID}, l.IDs...)
	}

	return l.IDs
}

// Identification is one proposed site for an ancient place.
type Identification struct {
	// ID is the site's id, such as "m39ac0b" for a modern place.
	ID string
	// Source is the kind of site: "modern", or another ancient place.
	Source string
	// Score is OpenBible.info's confidence, from 0 to 1000.
	Score int
	// LonLat is the site's point as "longitude,latitude", or "" if it has
	// none.
	LonLat string
}

// ModernPlace is one modern site, from OpenBible.info's modern.jsonl.
type ModernPlace struct {
	ID   string
	Name string
	// LonLat is the site's point as "longitude,latitude".
	LonLat string
	// Wikidata is the Wikidata item its coordinates come from, or "".
	Wikidata string
}

// ReadAncientPlaces reads ancient.jsonl: one JSON object per line.
func ReadAncientPlaces(r io.Reader) ([]AncientPlace, error) {
	type record struct {
		ID         string   `json:"id"`
		FriendlyID string   `json:"friendly_id"`
		Types      []string `json:"types"`
		Verses     []struct {
			OSIS string `json:"osis"`
		} `json:"verses"`
		Identifications []struct {
			ID       string `json:"id"`
			IDSource string `json:"id_source"`
			Score    struct {
				TimeTotal int `json:"time_total"`
			} `json:"score"`
			Resolutions []struct {
				LonLat string `json:"lonlat"`
			} `json:"resolutions"`
		} `json:"identifications"`
		LinkedData map[string]linkedIDs `json:"linked_data"`
	}

	return readJSONLines(r, "ancient.jsonl", func(rec record) AncientPlace {
		place := AncientPlace{
			ID: rec.ID, Name: rec.FriendlyID, Types: rec.Types,
			TIPNR: rec.LinkedData[linkedTIPNR].list(), Wikidata: rec.LinkedData[linkedWikidata].list(),
		}

		for _, v := range rec.Verses {
			place.Verses = append(place.Verses, v.OSIS)
		}

		for _, i := range rec.Identifications {
			id := Identification{ID: i.ID, Source: i.IDSource, Score: i.Score.TimeTotal}
			if len(i.Resolutions) > 0 {
				id.LonLat = i.Resolutions[0].LonLat
			}

			place.Identifications = append(place.Identifications, id)
		}

		return place
	})
}

// ReadModernPlaces reads modern.jsonl: one JSON object per line.
func ReadModernPlaces(r io.Reader) ([]ModernPlace, error) {
	type record struct {
		ID                string `json:"id"`
		FriendlyID        string `json:"friendly_id"`
		LonLat            string `json:"lonlat"`
		CoordinatesSource struct {
			ID   string `json:"id"`
			Type string `json:"type"`
		} `json:"coordinates_source"`
	}

	return readJSONLines(r, "modern.jsonl", func(rec record) ModernPlace {
		place := ModernPlace{ID: rec.ID, Name: rec.FriendlyID, LonLat: rec.LonLat}
		if rec.CoordinatesSource.Type == "wikidata" {
			place.Wikidata = rec.CoordinatesSource.ID
		}

		return place
	})
}

// readJSONLines decodes one JSON object per line into R and converts it.
func readJSONLines[R, T any](r io.Reader, file string, convert func(R) T) ([]T, error) {
	var result []T

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	for line := 1; scanner.Scan(); line++ {
		if len(scanner.Bytes()) == 0 {
			continue
		}

		var rec R
		if err := json.Unmarshal(scanner.Bytes(), &rec); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", file, line, err)
		}

		result = append(result, convert(rec))
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	return result, nil
}
