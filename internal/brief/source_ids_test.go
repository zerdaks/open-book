package brief

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/sources"
)

func TestNewSourceIDs(t *testing.T) {
	all := &sources.Sources{
		TheographicPeople: map[string]source.TheographicPerson{"recMoses": {}, "recAaron": {}},
		TheographicPlaces: map[string]source.TheographicPlace{"recEgypt": {}},
		TheographicGroups: map[string]source.TheographicGroup{"recLevi": {}},
		TheographicEvents: map[string]source.TheographicEvent{"recPlagues": {}},
		TIPNR: map[string]source.TIPNREntry{
			"Moses@Exo.2.10-Rev":  {Kind: "PERSON(s)", Tribe: "Tribe of Levi"},
			"Aaron@Exo.4.14-Heb":  {Kind: "PERSON(s)", Tribe: "Tribe of Levi"},
			"Adam@Gen.2.19-Jud":   {Kind: "PERSON(s)"},
			"Egypt@Gen.12.10-Rev": {Kind: "PLACE"},
			"Tekoa@1Ch.2.24":      {Kind: "PLACE+PERSON"},
			"Abib@Exo.13.4-Est":   {Kind: "OTHER"},
			"Amen@Num.5.22-Rev":   {Kind: "EXCLUDED OTHER"},
		},
		AncientPlaces: map[string]source.AncientPlace{"a2": {}, "a1": {}},
		ModernPlaces:  map[string]source.ModernPlace{"m1": {}},
	}

	assert.Equal(t, SourceIDs{
		Theographic: TheographicIDs{
			People: []string{"recAaron", "recMoses"},
			Places: []string{"recEgypt"},
			Groups: []string{"recLevi"},
			Events: []string{"recPlagues"},
		},
		TIPNR: TIPNRIDs{
			People: []string{"Aaron@Exo.4.14-Heb", "Adam@Gen.2.19-Jud", "Moses@Exo.2.10-Rev", "Tekoa@1Ch.2.24"},
			Places: []string{"Egypt@Gen.12.10-Rev", "Tekoa@1Ch.2.24"},
			Others: []string{"Abib@Exo.13.4-Est", "Amen@Num.5.22-Rev"},
			Tribes: []string{"Tribe of Levi"},
		},
		OpenBible: OpenBibleIDs{Places: []string{"a1", "a2"}, Sites: []string{"a1", "a2", "m1"}},
	}, NewSourceIDs(all))
}
