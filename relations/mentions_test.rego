package relations_test

import data.relations

# Verse 29 names Abraham twice, and the cross-reference to Genesis 12 isn't a verse.
test_mentions if {
	relations.notes == {
		"abraham": {"mentions": ["[[genesis-11#^v2|Genesis 11:2]]", "[[genesis-11#^v10|Genesis 11:10]]", "[[genesis-11#^v29|Genesis 11:29]]", "[[exodus-2#^v24|Exodus 2:24]]"]},
		"nahor": {"mentions": ["[[genesis-11#^v29|Genesis 11:29]]"]},
	} with data.vault.bible as {
		"exodus": {"exodus-2": "---\naliases:\n  - Exodus 2\n---\n\n24 God remembered His covenant with [[abraham|Abraham]]. ^v24\n"},
		"genesis": {"genesis-11": concat("\n", [
			"---",
			"aliases:",
			"  - Genesis 11",
			"---",
			"",
			"2 And [[abraham|Abram]] ==journeyed on==. ^v2",
			"",
			"3 And they settled there. ^v3",
			"",
			"10 This is the account of [[abraham|Abram]]. ^v10",
			"",
			"29 And [[abraham|Abram]] and [[nahor|Nahor]] took wives. [[abraham|Abram’s]] was Sarai. ^v29",
			"",
			"## Cross-references",
			"",
			"- Verse 2: [[genesis-12#^v1|Genesis 12:1]] (24), [[abraham|Abraham]] (3)",
			"",
		])},
	}
}
