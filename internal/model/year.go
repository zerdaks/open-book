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
