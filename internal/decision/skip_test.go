package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSkip(t *testing.T) {
	assert.Equal(t, map[string]Skip{
		"reccZB8SVU5bEMcgo": {Everywhere: true},
		"a32a4f8":           {Verses: []int{28, 31}},
	}, loadTestdata(t, "skip.yaml").Skip)
}
