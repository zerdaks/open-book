package borders

import (
	"errors"
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/write"
)

// Border is one description of a region's border, with its names resolved to
// note names.
type Border struct {
	// Region is the region's note name, such as "canaan", and RegionName its
	// readable name, such as "Canaan".
	Region, RegionName string
	// Verses lists the chapter's verses that give the description.
	Verses []int
	// Places lists the places' note names, in the order the outline joins them.
	Places []string
}

// minPlaces is the fewest places that make an outline.
const minPlaces = 3

var (
	errChapter = errors.New("chapter")
	errBorders = errors.New("borders")
)

// description is one description as a borders file gives it.
type description struct {
	Verses []int    `yaml:"verses"`
	Places []string `yaml:"border_places"`
}

// Read reads a chapter's borders file, <chapter>.yaml in fsys, the
// agent/borders folder. It returns the chapter's borders in the file's order,
// or the problems that stop them being written. It fails if the chapter is
// not imported or has no borders file.
func Read(fsys fs.FS, chapter string, decisions *write.Decisions) ([]Border, []string, error) {
	if _, _, err := brief.ParseChapter(chapter); err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errChapter, err)
	}

	if !decisions.HasChapter(chapter) {
		return nil, nil, fmt.Errorf("%w: %s has no decisions file: import it first", errChapter, chapter)
	}

	data, err := fs.ReadFile(fsys, chapter+".yaml")
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errBorders, err)
	}

	if problems := CheckShape(data); len(problems) > 0 {
		return nil, problems, nil
	}

	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errBorders, err)
	}

	var (
		borders  []Border
		problems []string
	)

	regions := root.Content[0]
	for i := 0; i < len(regions.Content); i += 2 {
		name := regions.Content[i].Value

		var descriptions []description
		if err := regions.Content[i+1].Decode(&descriptions); err != nil {
			return nil, nil, fmt.Errorf("%w: %s: %w", errBorders, name, err)
		}

		region, ok := decisions.Place(name)
		if !ok {
			problems = append(problems, name+": no decisions file decides a place of that name")
		}

		for j, d := range descriptions {
			b := Border{Region: region, RegionName: name, Verses: d.Verses}

			for _, p := range d.Places {
				place, ok := decisions.Place(p)
				if !ok {
					problems = append(problems, fmt.Sprintf("%s, description %d: no decisions file decides a place named %q", name, j+1, p))
				}

				b.Places = append(b.Places, place)
			}

			if len(d.Places) < minPlaces {
				problems = append(problems, fmt.Sprintf("%s, description %d: names %d places: an outline needs at least %d", name, j+1, len(d.Places), minPlaces))
			}

			borders = append(borders, b)
		}
	}

	if len(problems) > 0 {
		return nil, problems, nil
	}

	return borders, nil, nil
}
