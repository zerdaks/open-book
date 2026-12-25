package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheographicDate_Year(t *testing.T) {
	for date, want := range map[TheographicDate]int{
		"":           0,
		"-4003":      -4004,
		"-1":         -2,
		"0":          -1,
		"1":          1,
		"64":         64,
		"0030-05-01": 30,
	} {
		year, err := date.Year()
		require.NoError(t, err, date)
		assert.Equal(t, want, year, date)
	}
}

func TestTheographicDate_Year_Refuses(t *testing.T) {
	for _, date := range []TheographicDate{"unknown", "30 AD", "30.5", "0030-05", "0030-13-01"} {
		_, err := date.Year()
		require.ErrorContains(t, err, "not a date", date)
	}
}
