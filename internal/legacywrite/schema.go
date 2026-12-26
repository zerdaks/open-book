package legacywrite

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/vault"
)

//go:embed decisions.schema.yaml
var decisionsSchema []byte

// decisionsForm is the form of a decisions file. It cannot fail once its test
// passes.
var decisionsForm = mustCompile(decisionsSchema)

func mustCompile(data []byte) *vault.Schema {
	s, err := vault.NewSchema("decisions.schema.yaml", data)
	if err != nil {
		panic(err)
	}

	return s
}

// checkForm reports the first way a chapter's decisions file breaks its form,
// such as `"Lot" has wikidata "Lot", which is not an item ID, such as Q9181`.
func checkForm(form *vault.Schema, chapter string, data []byte) error {
	problems, err := form.Problems(data)
	if err != nil {
		return fmt.Errorf("%w: %s: %w", errDecision, chapter, err)
	}

	if len(problems) == 0 {
		return nil
	}

	p := problems[0]

	switch {
	case len(p.Path) == 0:
		return fmt.Errorf("%w: %s: %s", errDecision, chapter, p.Message)
	case len(p.Path) == 2 && isSection(p.Path[0]):
		return fmt.Errorf("%w: %s: %s %s", errDecision, chapter, strconv.Quote(p.Path[1]), p.Message)
	default:
		return fmt.Errorf("%w: %s: %s: %s", errDecision, chapter, strings.Join(p.Path, " "), p.Message)
	}
}

// isSection reports whether a decisions file's key lists entities, such as
// people.
func isSection(key string) bool {
	for _, folder := range folders {
		if folder == key {
			return true
		}
	}

	return false
}

// checkChoices reports a choice of a property the note type does not store.
func checkChoices(e *entity) string {
	for _, property := range sortedKeys(e.Choose) {
		if !vault.Stores(string(e.kind), property) {
			return fmt.Sprintf("chooses %s, which is not a choice for a %s", property, e.kind)
		}
	}

	return ""
}
