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

	year, err := d.theographicYear()
	if err != nil {
		return 0, err
	}

	return withoutYearZero(year), nil
}

// theographicYear returns the date's year as Theographic counts it, with a year 0.
func (d TheographicDate) theographicYear() (int, error) {
	year, err := strconv.Atoi(string(d))
	if err == nil {
		return year, nil
	}

	date, err := time.Parse(time.DateOnly, string(d))
	if err != nil {
		return 0, fmt.Errorf("not a date: %w", err)
	}

	return date.Year(), nil
}

func withoutYearZero(year int) int {
	if year <= 0 {
		return year - 1
	}

	return year
}
