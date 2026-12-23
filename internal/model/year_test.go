package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestYear_Century(t *testing.T) {
	for year, want := range map[Year]string{
		-2001: "21st century BC",
		-2000: "20th century BC",
		-1:    "1st century BC",
		0:     "",
		1:     "1st century AD",
		100:   "1st century AD",
		101:   "2nd century AD",
		201:   "3rd century AD",
		301:   "4th century AD",
		-1001: "11th century BC",
		-1101: "12th century BC",
		-1201: "13th century BC",
		-2101: "22nd century BC",
		-2201: "23rd century BC",
	} {
		assert.Equal(t, want, year.Century(), int(year))
	}
}

func TestWhen(t *testing.T) {
	assert.Equal(t, "1996 BC", Event{PointInTime: -1996}.When())
	assert.Equal(t, "5 BC to AD 30", Event{StartTime: -5, EndTime: 30}.When())
	assert.Empty(t, Event{}.When())

	assert.Equal(t, "1996 BC", Period{PointInTime: -1996}.When())
	assert.Equal(t, "2126 BC to 1921 BC", Period{StartTime: -2126, EndTime: -1921}.When())
	assert.Empty(t, Period{}.When())
}
