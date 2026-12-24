package bible

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChapters(t *testing.T) {
	assert.Len(t, Chapters, 1189)
	assert.Equal(t, "genesis-1", Chapters[0].String())
	assert.Equal(t, "genesis-50", Chapters[49].String())
	assert.Equal(t, "exodus-1", Chapters[50].String())
	assert.Equal(t, "revelation-22", Chapters[1188].String())
}
