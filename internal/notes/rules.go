package notes

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	errName         = errors.New("name is not lowercase words with hyphens")
	errSharedName   = errors.New("name is already used")
	errFolder       = errors.New("not in one of the vault's folders")
	errChapter      = errors.New("not a chapter")
	errNoProperties = errors.New(`no properties between two "---" lines`)
	errText         = errors.New("text outside a chapter")
)

// validName matches a name such as "terah-son-of-nahor".
var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// validate returns the first rule that the file breaks.
func (n noteFile) validate() error {
	rules := []func() error{
		n.nameIsValid,
		n.nameIsUnique,
		n.folderIsKnown,
		n.chapterIsReal,
		n.hasProperties,
		n.onlyChaptersHaveText,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// nameIsValid checks the names of the folders too.
func (n noteFile) nameIsValid() error {
	for part := range strings.SplitSeq(strings.TrimSuffix(n.path, ".md"), "/") {
		if !validName.MatchString(part) {
			return fmt.Errorf("%w: %q", errName, part)
		}
	}

	return nil
}

func (n noteFile) nameIsUnique() error {
	if n.sameName != "" {
		return fmt.Errorf("%w by %s", errSharedName, n.sameName)
	}

	return nil
}

func (n noteFile) folderIsKnown() error {
	switch n.folder {
	case "bible", "people", "places", "groups", "events", "periods", "borders":
		return nil
	}

	return errFolder
}

func (n noteFile) chapterIsReal() error {
	if n.folder == "bible" && !isChapter(n.name) {
		return fmt.Errorf("%w: %q", errChapter, n.name)
	}

	return nil
}

func (n noteFile) hasProperties() error {
	if n.properties == nil {
		return errNoProperties
	}

	return nil
}

func (n noteFile) onlyChaptersHaveText() error {
	if n.folder != "bible" && len(bytes.TrimSpace(n.text)) > 0 {
		return errText
	}

	return nil
}
