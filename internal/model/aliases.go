package model

// Aliases holds a note's names, the readable one first.
type Aliases []string

// Name returns the readable name, such as "Terah (son of Nahor)".
func (a Aliases) Name() string {
	if len(a) == 0 {
		return ""
	}

	return a[0]
}
