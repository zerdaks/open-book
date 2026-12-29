// Command ruledata prints one YAML document with everything the rules in rules check. It
// puts the first YAML document of each file, which in a note is its front matter, under the
// file's path without the extension, split at "/" and ".". So
// docs/decisions/genesis-11.yaml is data.docs.decisions["genesis-11"] in a rule, and
// internal/model/place.schema.yaml is data.internal.model.place.schema.
//
// Usage:
//
//	ruledata
//
// It exits 1 if it cannot read a file or is given arguments.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"
)

var errUsage = errors.New("usage: ruledata")

var patterns = []string{
	"docs/briefs/*.yaml",
	"docs/decisions/*.yaml",
	"internal/write/mappings/*.yaml",
	"internal/model/*.yaml",
	"vault/*/*.md",
	"vault/bible/*/*.md",
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.DirFS(".")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, folder fs.FS) error {
	if len(args) > 0 {
		return errUsage
	}

	data := map[string]any{}

	for _, pattern := range patterns {
		files, err := fs.Glob(folder, pattern)
		if err != nil {
			return fmt.Errorf("%s: %w", pattern, err)
		}

		for _, file := range files {
			document, err := load(folder, file)
			if err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}

			add(data, file, document)
		}
	}

	saved, err := yaml.Marshal(data)
	if err != nil {
		return fmt.Errorf("save: %w", err)
	}

	if _, err = stdout.Write(saved); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	return nil
}

// load reads only the first YAML document, since a note's text after it is not YAML. It
// returns nil for an empty file, such as the decisions on a chapter that names nobody.
func load(folder fs.FS, file string) (any, error) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	var document any

	err = yaml.NewDecoder(bytes.NewReader(data)).Decode(&document)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("load: %w", err)
	}

	return document, nil
}

func add(data map[string]any, file string, document any) {
	name := strings.TrimSuffix(file, path.Ext(file))
	keys := strings.Split(strings.ReplaceAll(name, ".", "/"), "/")
	last := len(keys) - 1

	for _, key := range keys[:last] {
		inner, ok := data[key].(map[string]any)
		if !ok {
			inner = map[string]any{}
			data[key] = inner
		}

		data = inner
	}

	data[keys[last]] = document
}
