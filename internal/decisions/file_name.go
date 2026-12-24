package decisions

import (
	"regexp"
	"strings"
)

var (
	apostrophes   = strings.NewReplacer("'", "", "’", "")
	notInFileName = regexp.MustCompile(`[^a-z0-9]+`)
)

// newFileName returns the file name of an entry's note, such as "haran-city" for
// "Haran (city)", or nothing if the name has no letter from A to Z or digit.
func newFileName(name string) string {
	name = apostrophes.Replace(strings.ToLower(name))

	return strings.Trim(notInFileName.ReplaceAllString(name, "-"), "-")
}
