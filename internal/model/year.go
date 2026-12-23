package model

import "fmt"

// Year is negative for BC, or 0 for no date.
type Year int

// String returns "1996 BC", "AD 30", or "" for no date.
func (y Year) String() string {
	switch {
	case y < 0:
		return fmt.Sprintf("%d BC", -int(y))
	case y > 0:
		return fmt.Sprintf("AD %d", int(y))
	default:
		return ""
	}
}

// Century returns "20th century BC", "1st century AD", or "" for no date.
func (y Year) Century() string {
	switch {
	case y < 0:
		return ordinal((-int(y)-1)/100+1) + " century BC"
	case y > 0:
		return ordinal((int(y)-1)/100+1) + " century AD"
	default:
		return ""
	}
}

// ordinal returns "1st", "2nd", "3rd", "11th" or "21st".
func ordinal(n int) string {
	suffix := "th"

	switch {
	case n%100 >= 11 && n%100 <= 13:
	case n%10 == 1:
		suffix = "st"
	case n%10 == 2:
		suffix = "nd"
	case n%10 == 3:
		suffix = "rd"
	}

	return fmt.Sprintf("%d%s", n, suffix)
}

// when needs an end if there is a start, as the schemas do.
func when(point, start, end Year) string {
	switch {
	case point != 0:
		return point.String()
	case start != 0:
		return start.String() + " to " + end.String()
	default:
		return ""
	}
}
