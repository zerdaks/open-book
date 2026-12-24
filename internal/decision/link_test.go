package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLink(t *testing.T) {
	assert.Equal(t, map[int][]Link{
		4:  {{Words: "Abram", Name: "Abraham"}, {Words: "Israel"}},
		12: {{Words: "Babel", Name: "Babylon"}},
	}, loadTestdata(t, "link.yaml").Links)
}
