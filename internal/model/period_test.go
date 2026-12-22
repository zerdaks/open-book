package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPeriod(t *testing.T) {
	for _, file := range []string{"period.yaml", "period-span.yaml"} {
		_, err := LoadNote[Period](readSchemas(t).Period.Head, readTestdata(t, file))
		require.NoError(t, err, file)
	}
}
