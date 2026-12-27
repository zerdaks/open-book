package write

import (
	"errors"
	"fmt"

	"github.com/tidwall/gjson"
)

var (
	errMissing = errors.New("missing")
	errExtra   = errors.New("extra")
)

// pathPair holds the paths to the values there should be, and to the items there are.
type pathPair struct {
	name      string
	want, got []string
}

// checkPairs returns the first difference between what a pair's paths find.
func checkPairs(document []byte, ids map[string][]string, pairs []pathPair) error {
	for _, pair := range pairs {
		if err := pair.check(document, ids); err != nil {
			return fmt.Errorf("%s: %w", pair.name, err)
		}
	}

	return nil
}

// check needs only one value to match in an item such as ["rec1", "Haran@Gen.11.26-"].
func (p pathPair) check(document []byte, ids map[string][]string) error {
	values := gjson.ParseBytes(findValue(document, ids, p.want)).Array()
	items := gjson.ParseBytes(findValue(document, ids, p.got)).Array()

	wanted := map[string]bool{}
	for _, value := range values {
		wanted[value.Raw] = true
	}

	covered := map[string]bool{}

	for _, item := range items {
		matches := false

		for _, value := range item.Array() {
			covered[value.Raw] = true
			matches = matches || wanted[value.Raw]
		}

		if !matches {
			return fmt.Errorf("%w: %s", errExtra, item.Raw)
		}
	}

	for _, value := range values {
		if !covered[value.Raw] {
			return fmt.Errorf("%w: %s", errMissing, value.Raw)
		}
	}

	return nil
}
