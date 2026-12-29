package source

import (
	"encoding/json"
	"fmt"
	"strings"
)

// TheographicNames is a list of names. The file has them as text, such as "Ner,Jehiel" or
// "Zion, Jebus".
type TheographicNames []string

// UnmarshalJSON reads the file's text.
func (n *TheographicNames) UnmarshalJSON(value []byte) error {
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return fmt.Errorf("names: %w", err)
	}

	names := strings.Split(text, ",")
	for i, name := range names {
		names[i] = strings.TrimSpace(name)
	}

	*n = names

	return nil
}
