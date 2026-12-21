// Package borders writes the border notes of a chapter from its borders file,
// agent/borders/<book>-<chapter>.yaml.
package borders

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/vault"
)

//go:embed borders.schema.yaml
var bordersSchema []byte

// bordersForm is the form of a borders file. It cannot fail once its test
// passes.
var bordersForm = mustCompile(bordersSchema)

func mustCompile(data []byte) *vault.Schema {
	s, err := vault.NewSchema("borders.schema.yaml", data)
	if err != nil {
		panic(err)
	}

	return s
}

// CheckShape reports every way a borders file breaks its form, each with its
// region and description, such as `Canaan, description 1: has no border_places`.
func CheckShape(data []byte) []string {
	found, err := bordersForm.Problems(data)
	if err != nil {
		return []string{err.Error()}
	}

	problems := make([]string, 0, len(found))

	for _, p := range found {
		where := make([]string, 0, len(p.Path))

		for i, key := range p.Path {
			if n, err := strconv.Atoi(key); i == 1 && err == nil {
				key = fmt.Sprintf("description %d", n+1)
			}

			where = append(where, key)
		}

		if len(where) == 0 {
			problems = append(problems, p.Message)
		} else {
			problems = append(problems, strings.Join(where, ", ")+": "+p.Message)
		}
	}

	return problems
}
