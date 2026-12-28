package brief

import (
	"maps"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/sources"
)

// SourceIDs is every ID in the sources, sorted.
type SourceIDs struct {
	Theographic TheographicIDs `yaml:"theographic"`
	TIPNR       TIPNRIDs       `yaml:"tipnr"`
	OpenBible   OpenBibleIDs   `yaml:"openbible"`
}

type TheographicIDs struct {
	People []string `yaml:"people"`
	Places []string `yaml:"places"`
	Groups []string `yaml:"groups"`
	Events []string `yaml:"events"`
}

type TIPNRIDs struct {
	People []string `yaml:"people"`
	Places []string `yaml:"places"` // a "PLACE+PERSON" is in both
	Others []string `yaml:"others"`
	Tribes []string `yaml:"tribes"` // "Tribe of Levi", which has no entry of its own
}

type OpenBibleIDs struct {
	Places []string `yaml:"places"` // ancient places
	Sites  []string `yaml:"sites"`  // ancient and modern places, since a site can be either
}

func NewSourceIDs(all *sources.Sources) SourceIDs {
	ancient, modern := slices.Sorted(maps.Keys(all.AncientPlaces)), slices.Sorted(maps.Keys(all.ModernPlaces))

	sites := slices.Concat(ancient, modern)
	slices.Sort(sites)

	return SourceIDs{
		Theographic: TheographicIDs{
			People: slices.Sorted(maps.Keys(all.TheographicPeople)),
			Places: slices.Sorted(maps.Keys(all.TheographicPlaces)),
			Groups: slices.Sorted(maps.Keys(all.TheographicGroups)),
			Events: slices.Sorted(maps.Keys(all.TheographicEvents)),
		},
		TIPNR:     newTIPNRIDs(all),
		OpenBible: OpenBibleIDs{Places: ancient, Sites: sites},
	}
}

func newTIPNRIDs(all *sources.Sources) TIPNRIDs {
	var ids TIPNRIDs

	tribes := map[string]bool{}

	for _, id := range slices.Sorted(maps.Keys(all.TIPNR)) {
		entry := all.TIPNR[id]
		person, place := strings.Contains(entry.Kind, "PERSON"), strings.Contains(entry.Kind, "PLACE")

		if person {
			ids.People = append(ids.People, id)
		}

		if place {
			ids.Places = append(ids.Places, id)
		}

		if !person && !place {
			ids.Others = append(ids.Others, id)
		}

		if entry.Tribe != "" {
			tribes[entry.Tribe] = true
		}
	}

	ids.Tribes = slices.Sorted(maps.Keys(tribes))

	return ids
}
