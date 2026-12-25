package source

import (
	"fmt"
	"strconv"
	"time"
)

// TheographicDate is a date as Theographic writes it, such as "-4003" or "0030-05-01".
type TheographicDate string

// Year returns the date's year as we count it, or 0 if there is no date.
// Theographic counts a year 0 and we do not: its 0 is our -1, which is 1 BC.
func (d TheographicDate) Year() (int, error) {
	if d == "" {
		return 0, nil
	}

	year, err := strconv.Atoi(string(d))
	if err != nil {
		date, dateErr := time.Parse(time.DateOnly, string(d))
		if dateErr != nil {
			return 0, fmt.Errorf("not a date: %w", dateErr)
		}

		year = date.Year()
	}

	if year <= 0 {
		year--
	}

	return year, nil
}
