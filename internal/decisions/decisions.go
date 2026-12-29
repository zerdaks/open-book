// Package decisions loads the agent's decisions on every chapter.
package decisions

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
)

// Decisions holds the entries of every chapter by their readable names, such as
// "Haran (city)". Links and Skips have every chapter that has a file, even an empty one.
type Decisions struct {
	People  map[string]decision.Person          `json:"people"`
	Places  map[string]decision.Place           `json:"places"`
	Groups  map[string]decision.Group           `json:"groups"`
	Events  map[string]decision.Event           `json:"events"`
	Periods map[string]decision.Period          `json:"periods"`
	Links   map[string]map[int][]decision.Link  `json:"links"` // by chapter, such as "genesis-11", then verse number
	Skips   map[string]map[string]decision.Skip `json:"skip"`  // by chapter, then source ID
}

// Load reads each .yaml file in the folder, and stops at the first bad one.
func Load(folder fs.FS) (*Decisions, error) {
	schema, err := decision.LoadSchema()
	if err != nil {
		return nil, fmt.Errorf("loading decisions: %w", err)
	}

	files, err := fs.ReadDir(folder, ".")
	if err != nil {
		return nil, fmt.Errorf("loading decisions: %w", err)
	}

	all := &Decisions{
		People:  map[string]decision.Person{},
		Places:  map[string]decision.Place{},
		Groups:  map[string]decision.Group{},
		Events:  map[string]decision.Event{},
		Periods: map[string]decision.Period{},
		Links:   map[string]map[int][]decision.Link{},
		Skips:   map[string]map[string]decision.Skip{},
	}

	for _, entry := range files {
		file := entry.Name()
		if path.Ext(file) != ".yaml" {
			continue
		}

		chapter, err := bible.ParseChapter(strings.TrimSuffix(file, ".yaml"))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}

		data, err := fs.ReadFile(folder, file)
		if err != nil {
			return nil, fmt.Errorf("reading decisions: %w", err)
		}

		loaded, err := decision.Load(schema, data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}

		all.add(chapter.String(), loaded)
	}

	return all, nil
}

func (d *Decisions) GroupsIn(chapter bible.Chapter) map[string]decision.Group {
	return linkedIn(d.Links[chapter.String()], d.Groups)
}

func (d *Decisions) PeopleIn(chapter bible.Chapter) map[string]decision.Person {
	return linkedIn(d.Links[chapter.String()], d.People)
}

func (d *Decisions) PlacesIn(chapter bible.Chapter) map[string]decision.Place {
	return linkedIn(d.Links[chapter.String()], d.Places)
}

func (d *Decisions) add(chapter string, loaded *decision.Decision) {
	maps.Copy(d.People, loaded.People)
	maps.Copy(d.Places, loaded.Places)
	maps.Copy(d.Groups, loaded.Groups)
	maps.Copy(d.Events, loaded.Events)
	maps.Copy(d.Periods, loaded.Periods)

	d.Links[chapter] = loaded.Links
	d.Skips[chapter] = loaded.Skip
}

// linkedIn returns the entries that the verses link to, by name.
func linkedIn[T any](verses map[int][]decision.Link, entries map[string]T) map[string]T {
	linked := map[string]T{}

	for _, links := range verses {
		for _, link := range links {
			if entry, ok := entries[link.Name]; ok {
				linked[link.Name] = entry
			}
		}
	}

	return linked
}
