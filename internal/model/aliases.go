package model

import (
	"slices"
	"strings"
)

// Aliases holds a note's names, the readable one first.
type Aliases []string

// Name returns the readable name, such as "Terah (son of Nahor)".
func (a Aliases) Name() string {
	if len(a) == 0 {
		return ""
	}

	return a[0]
}

// ShortName returns the name without its brackets, such as "Haran" for "Haran (city)".
func (a Aliases) ShortName() string {
	short, _, _ := strings.Cut(a.Name(), " (")

	return short
}

// OtherNames returns the names after the first, without "Haran" for "Haran (city)".
func (a Aliases) OtherNames() []string {
	names := make([]string, 0, len(a)) // not nil, which JSON writes as null

	for i, alias := range a {
		if i > 0 && alias != a.ShortName() {
			names = append(names, alias)
		}
	}

	return names
}

// withShortName adds "Haran" after "Haran (city)", unless it is already there.
func (a Aliases) withShortName() Aliases {
	if len(a) == 0 {
		return a
	}

	for _, alias := range a {
		if alias == a.ShortName() {
			return a
		}
	}

	return slices.Concat(a[:1], Aliases{a.ShortName()}, a[1:])
}
