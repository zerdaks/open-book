package checks

# Every link must have the right name, wherever it is in the briefs, the decisions, the
# relations or the notes: its entry's name, or for a verse, the verse it opens. Other rules
# check some of these links too, but only in the fields they know.
#
# Wrong, since the entry is Egypt (land):
#
#   location:
#     - "[[egypt-land|Egypt]]"
problem contains sprintf("%s: %s has the wrong name", [concat("/", [sprintf("%v", [key]) | some key in path]), link]) if {
	walk({"docs": data.docs, "vault": data.vault}, [path, text])
	is_string(text)
	some link in regex.find_n(`\[\[[^\]]+\]\]`, text, -1)
	not named_right(link, path)
}

named_right(link, _) if link in entry_links

named_right(link, _) if names_verse(link)

# A chapter's text keeps the translation's words, such as "[[abraham|Abram]]".
named_right(link, path) if {
	array.slice(path, 0, 2) == ["vault", "bible"]
	not contains(link, "#")
}

# A border links to places without their names, such as "[[babylon]]".
named_right(link, path) if {
	array.slice(path, 0, 2) == ["vault", "borders"]
	not regex.match(`[#|]`, link)
}

# A border has no name to show.
named_right(link, _) if data.vault.borders[trim(link, "[]")]

# A work or a claim has no entry, so its name is in its note.
named_right(link, _) if {
	some kind in ["works", "claims"]
	some file, note in data.vault[kind]
	link == sprintf("[[%s|%s]]", [file, note.aliases[0]])
}

entry_links contains link_to(name) if some name in entry_names
