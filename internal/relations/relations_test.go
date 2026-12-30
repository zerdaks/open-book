package relations

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
)

func TestLoad(t *testing.T) {
	relations, err := Load([]byte(`{"terah": {"children": ["[[abraham]]", "[[sarah]]"]}}`))
	require.NoError(t, err)
	assert.Equal(t, Relations{
		"terah": {Children: []model.Link{{Note: "abraham"}, {Note: "sarah"}}},
	}, relations)
}

func TestLoad_NotALink(t *testing.T) {
	_, err := Load([]byte(`{"terah": {"children": ["abraham"]}}`))
	require.ErrorContains(t, err, `not a link: "abraham"`)
}
