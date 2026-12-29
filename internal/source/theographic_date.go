package source

import (
	"fmt"
	"strconv"
	"time"
)

// TheographicDate is a date such as "-4003" or "0030-05-01".
type TheographicDate string

// Year returns the date's year as we count it, or 0 if there is no date.
// Theographic counts a year 0 and we do not: its 0 is our -1, which is 1 BC.
func (d TheographicDate) Year() (int, error) {
	if d == "" {
		return 0, nil
	}

	date, err := d.date()
	if err != nil {
		return 0, err
	}

	return withoutYearZero(date.Year()), nil
}

// date returns the date as Theographic counts it, with a year 0. A year on its own is its
// 1 January.
func (d TheographicDate) date() (time.Time, error) {
	year, err := strconv.Atoi(string(d))
	if err == nil {
		return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC), nil
	}

	date, err := time.Parse(time.DateOnly, string(d))
	if err != nil {
		return time.Time{}, fmt.Errorf("not a date: %w", err)
	}

	return date, nil
}

func withoutYearZero(year int) int {
	if year <= 0 {
		return year - 1
	}

	return year
}
