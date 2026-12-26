package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPeriod(t *testing.T) {
	for _, file := range []string{"period.md", "period-span.md"} {
		_, err := LoadNote[Period](readSchemas(t).Period, readTestdata(t, file))
		require.NoError(t, err, file)
	}
}
